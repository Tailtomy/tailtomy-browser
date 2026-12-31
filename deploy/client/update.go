package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed version.txt
var embeddedVersion string
var currentVersion = strings.TrimSpace(embeddedVersion)

const upstream = "Tailtomy/tailtomy-browser"
const releaseAPI = "https://api.github.com/repos/" + upstream + "/releases?per_page=100"
const maxPackage = 64 << 20

var versionRE = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(?:-beta\.([1-9][0-9]{0,8}))?$`)
var digestRE = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
var invalidRelease = errors.New("invalid release")

func versionOrder(tag string) []int {
	m := versionRE.FindStringSubmatch(tag)
	if m == nil {
		return nil
	}
	n := make([]int, 4)
	for i, x := range m[1:] {
		n[i], _ = strconv.Atoi(x)
	}
	if m[4] == "" {
		n[3] = 1000000000
	}
	return n
}

type releaseAsset struct {
	Name, Digest, State string
	Size                int64
}
type releaseInfo struct {
	Tag               string `json:"tag_name"`
	Draft, Prerelease bool
	Assets            []releaseAsset
}
type updatePlan struct {
	Current, Latest, Digest string
	asset                   releaseAsset
}

func packageName(tag, platform string) string {
	suffix := "-x64.tar.gz"
	if platform == "windows" {
		suffix = "-x64.zip"
	}
	return "tailtomy-browser-" + tag + "-" + platform + suffix
}
func selectUpdate(rows []releaseInfo, current, platform string) (updatePlan, error) {
	p := updatePlan{Current: current, Latest: current}
	if versionOrder(current) == nil || len(rows) == 0 {
		return p, invalidRelease
	}
	beta := strings.Contains(current, "-beta.")
	for _, r := range rows {
		if r.Draft || (!beta && (r.Prerelease || strings.Contains(r.Tag, "-beta."))) || slices.Compare(versionOrder(r.Tag), versionOrder(p.Latest)) <= 0 {
			continue
		}
		p.Latest = r.Tag
		p.asset = releaseAsset{}
		for _, a := range r.Assets {
			if a.Name == packageName(r.Tag, platform) {
				p.asset = a
			}
		}
	}
	a := p.asset
	if p.Latest != current && (a.State != "uploaded" || a.Size <= 0 || a.Size > maxPackage || !digestRE.MatchString(a.Digest)) {
		return p, invalidRelease
	}
	p.Digest = a.Digest
	return p, nil
}
func releaseGet(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "TailtomyBrowser/"+currentVersion)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.ContentLength > limit {
		return nil, invalidRelease
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, invalidRelease
	}
	return data, nil
}
func githubClient() *http.Client {
	return &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		h := r.URL.Host
		if len(via) > 4 || r.URL.Scheme != "https" || r.URL.User != nil || (h != "release-assets.githubusercontent.com" && h != "objects.githubusercontent.com") {
			return invalidRelease
		}
		return nil
	}}
}
func findUpdate(ctx context.Context, c *http.Client) (updatePlan, error) {
	b, e := releaseGet(ctx, c, releaseAPI, 8<<20)
	if e != nil {
		return updatePlan{}, e
	}
	var rows []releaseInfo
	if json.Unmarshal(b, &rows) != nil || runtime.GOARCH != "amd64" {
		return updatePlan{}, invalidRelease
	}
	return selectUpdate(rows, currentVersion, runtime.GOOS)
}
func binaries(platform string) []string {
	if platform == "windows" {
		return []string{"TailtomyBrowser.exe", "TailtomyBrowser-cli.exe"}
	}
	return []string{"tailtomy-browser"}
}

// Never use a path supplied by an archive as a filesystem destination.
func unpackUpdate(data []byte, p updatePlan, platform, dir string) error {
	if int64(len(data)) != p.asset.Size || fmt.Sprintf("sha256:%x", sha256.Sum256(data)) != p.asset.Digest {
		return invalidRelease
	}
	names := binaries(platform)
	write := func(name string, r io.Reader, size int64) error {
		if size < 4 || size > maxPackage {
			return invalidRelease
		}
		b, e := io.ReadAll(io.LimitReader(r, size+1))
		magic := "\x7fELF"
		if platform == "windows" {
			magic = "MZ"
		}
		if e != nil || int64(len(b)) != size || !bytes.HasPrefix(b, []byte(magic)) {
			return invalidRelease
		}
		f, e := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
		if e != nil {
			return e
		}
		_, e = f.Write(b)
		if e == nil {
			e = f.Sync()
		}
		return errors.Join(e, f.Close())
	}
	if platform == "windows" {
		z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if e != nil {
			return e
		}
		for _, f := range z.File {
			if !slices.Contains(names, f.Name) {
				continue
			}
			if !f.Mode().IsRegular() {
				return invalidRelease
			}
			r, e := f.Open()
			if e != nil {
				return e
			}
			e = write(f.Name, r, int64(f.UncompressedSize64))
			r.Close()
			if e != nil {
				return e
			}
		}
	} else {
		g, e := gzip.NewReader(bytes.NewReader(data))
		if e != nil {
			return e
		}
		defer g.Close()
		t := tar.NewReader(io.LimitReader(g, 3*maxPackage))
		for {
			h, e := t.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				return e
			}
			if h.Name != strings.TrimSuffix(p.asset.Name, ".tar.gz")+"/"+names[0] {
				continue
			}
			if h.Typeflag != tar.TypeReg {
				return invalidRelease
			}
			if e = write(names[0], t, h.Size); e != nil {
				return e
			}
		}
	}
	for _, n := range names {
		if _, e := os.Stat(filepath.Join(dir, n)); e != nil {
			return e
		}
	}
	return nil
}
