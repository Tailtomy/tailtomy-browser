package main

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
)

type tsSetup struct {
	Busy    bool
	Message string
}

var installTailscale func() string // Windows only.

func (a *app) beginTSInstall() bool {
	a.Lock()
	defer a.Unlock()
	if installTailscale == nil || a.ts.Busy || (a.v.State != "setup" && a.v.State != "local") {
		return false
	}
	a.ts = tsSetup{true, "公式インストーラーを取得・署名確認しています。Windows の案内に従ってください。"}
	go func() {
		result := installTailscale()
		a.Lock()
		a.ts = tsSetup{false, result}
		a.Unlock()
	}()
	return true
}

const tsStable = "https://pkgs.tailscale.com/stable/"

var tsFilename = regexp.MustCompile(`^tailscale-setup-[0-9]+\.[0-9]+\.[0-9]+-amd64\.msi$`)

func tsInstallerURL(body io.Reader) string {
	var release struct{ MSIs struct{ AMD64 string } }
	data, err := io.ReadAll(io.LimitReader(body, 65537))
	if err != nil || len(data) > 65536 || json.Unmarshal(data, &release) != nil || !tsFilename.MatchString(release.MSIs.AMD64) {
		return ""
	}
	return tsStable + release.MSIs.AMD64
}

func (a *app) installRequest(w http.ResponseWriter, x action) {
	if !x.Consent || !a.beginTSInstall() {
		w.WriteHeader(http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
