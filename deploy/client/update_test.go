package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateSelection(t *testing.T) {
	if versionOrder(currentVersion) == nil {
		t.Fatal(currentVersion)
	}
	row := func(tag string) releaseInfo {
		return releaseInfo{Tag: tag, Prerelease: strings.Contains(tag, "beta"), Assets: []releaseAsset{{Name: packageName(tag, "linux"), State: "uploaded", Size: 1024, Digest: "sha256:" + strings.Repeat("0", 64)}}}
	}
	draft := row("v9.0.0")
	draft.Draft = true
	rows := []releaseInfo{draft, row("v1.0.0-beta.10"), row("v1.0.0-beta.2"), row("v0.9.0"), row("v1.0.0-beta.12/../bad")}
	for cur, want := range map[string]string{"v0.2.0-beta.1": "v1.0.0-beta.10", "v0.2.0": "v0.9.0", "v1.0.0": "v1.0.0", "v1.0.0-beta.11": "v1.0.0-beta.11"} {
		p, e := selectUpdate(rows, cur, "linux")
		if e != nil || p.Latest != want {
			t.Fatal(cur, p, e)
		}
	}
	rows = append(rows, row("v1.0.0"))
	if p, e := selectUpdate(rows, "v1.0.0-beta.10", "linux"); e != nil || p.Latest != "v1.0.0" {
		t.Fatal(p, e)
	}
	rows[len(rows)-1].Assets[0].Digest = ""
	if _, e := selectUpdate(rows, "v0.2.0", "linux"); e == nil {
		t.Fatal("missing digest")
	}
	if _, e := selectUpdate(rows, "v0.2.0", "windows"); e == nil {
		t.Fatal("missing platform")
	}
}
func TestUpdateArchives(t *testing.T) {
	for _, platform := range []string{"windows", "linux"} {
		for _, bad := range []string{"", "missing", "duplicate", "digest", "corrupt"} {
			var b bytes.Buffer
			tag := "v1.0.0"
			name := packageName(tag, platform)
			names := binaries(platform)
			if bad == "missing" {
				names = names[1:]
			}
			if bad == "duplicate" {
				names = append(names, names[0])
			}
			names = append(names, "../outside", "stream.json")
			if platform == "windows" {
				z := zip.NewWriter(&b)
				for _, n := range names {
					w, _ := z.Create(n)
					fmt.Fprint(w, "MZtest")
				}
				z.Close()
			} else {
				g := gzip.NewWriter(&b)
				w := tar.NewWriter(g)
				for _, n := range names {
					w.WriteHeader(&tar.Header{Name: strings.TrimSuffix(name, ".tar.gz") + "/" + n, Size: 4, Mode: 0755})
					w.Write([]byte("\x7fELF"))
				}
				w.Close()
				g.Close()
			}
			p := updatePlan{Latest: tag, asset: releaseAsset{Name: name, Size: int64(b.Len()), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(b.Bytes()))}}
			if bad == "digest" {
				p.asset.Digest = ""
			}
			if bad == "corrupt" {
				b.Bytes()[0] ^= 1
			}
			dir := filepath.Join(t.TempDir(), "stage")
			os.Mkdir(dir, 0700)
			e := unpackUpdate(b.Bytes(), p, platform, dir)
			if (e != nil) != (bad != "") {
				t.Fatal(platform, bad, e)
			}
			for _, f := range []string{"../outside", "stream.json"} {
				if _, err := os.Stat(filepath.Join(dir, f)); !os.IsNotExist(err) {
					t.Fatal(f)
				}
			}
		}
	}
}
func TestBinaryRollback(t *testing.T) {
	for _, mode := range []string{"missing", "failed start", "ok"} {
		dir, stage, backup := t.TempDir(), t.TempDir(), t.TempDir()
		names := binaries("windows")
		for i, n := range names {
			os.WriteFile(filepath.Join(dir, n), []byte("old"), 0700)
			if mode != "missing" || i == 0 {
				os.WriteFile(filepath.Join(stage, n), []byte("new"), 0700)
			}
		}
		e := replaceBinaries(dir, stage, backup, names, func() error {
			if mode == "failed start" {
				return errors.New("failed")
			}
			return nil
		})
		if (e == nil) != (mode == "ok") {
			t.Fatal(mode, e)
		}
		for _, n := range names {
			b, _ := os.ReadFile(filepath.Join(dir, n))
			want := "old"
			if mode == "ok" {
				want = "new"
				prev, _ := os.ReadFile(filepath.Join(backup, n))
				if string(prev) != "old" {
					t.Fatal(n)
				}
			}
			if string(b) != want {
				t.Fatal(mode, n, string(b))
			}
		}
	}
}
func TestUpdateAuth(t *testing.T) {
	a := &app{key: "test", controlKey: "cli"}
	for _, path := range []string{"/update/check", "/update/apply", "/control?update-apply"} {
		for _, originValue := range []string{"", "https://other.invalid", origin} {
			req := httptest.NewRequest("POST", origin+path, nil)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", originValue)
			if originValue != origin {
				req.Header.Set("X-Panel", "test")
			}
			w := httptest.NewRecorder()
			a.ServeHTTP(w, req)
			if w.Code != 403 {
				t.Fatal(path, w.Code)
			}
		}
	}
	if updateCLI([]string{"apply"}) == nil {
		t.Fatal("confirmation missing")
	}
}
