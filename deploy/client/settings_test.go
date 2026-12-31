package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app", "stream.json")
	a := &app{key: "fixture"}
	a.loadSettings(path)
	if a.saved != presets[1] {
		t.Fatal("default")
	}
	for _, p := range presets {
		if !p.valid() {
			t.Fatal("preset")
		}
	}
	put := func(body, source, key string) int {
		r := httptest.NewRequest("POST", origin+"/settings", strings.NewReader(body))
		r.Header.Set("X-Panel", key)
		r.Header.Set("Origin", source)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w.Code
	}
	custom := settings{960, 1706, 45, 6, 125, "vp9enc", "auto", true, "password", "custom.id", "https://example.org/?a=1&b=2#start", false, false, true, false, "fullscreen", false}
	if err := saveCredential(path, custom.UserID, "sample-password"); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(custom)
	for _, test := range []struct {
		body, src, key string
		want           int
	}{
		{string(raw), origin, "", 403}, {string(raw), "http://other.example", a.key, 403},
		{string(raw) + "{}", origin, a.key, 400}, {strings.Replace(string(raw), "{", `{"Password":"not-a-setting",`, 1), origin, a.key, 400},
		{string(raw), origin, a.key, 204}} {
		if v := put(test.body, test.src, test.key); v != test.want {
			t.Fatalf("%d want %d", v, test.want)
		}
	}
	custom.Codec = "auto" // Old single-codec selections migrate to negotiation.
	b := &app{}
	b.loadSettings(path)
	if b.snapshot() != custom || b.saved.screen() != "960x1706x24" {
		t.Fatal("reload")
	}
	if err := b.saveSettings(presets[0]); err != nil || *b.active != custom || b.saved != presets[0] {
		t.Fatal("live value changed")
	}
	bad := custom
	for _, change := range []func(){func() { bad.StartURL = "javascript:void(0)" }, func() { bad.StartURL = "https://login:pass@example.org/" }, func() { bad.Width = 1206 }, func() { bad.Height = 1401 }, func() { bad.Mbps = 0 }, func() { bad.Scale = 240 }, func() { bad.FPS = 90 }, func() { bad.Encoding = "shell" }, func() { bad.Codec = "bad" }, func() { bad.Width = 3840; bad.Height = 3840 }} {
		bad = custom
		change()
		if b.saveSettings(bad) == nil {
			t.Fatal("accepted unsupported value")
		}
	}
	c := &app{}
	c.loadSettings(path)
	if c.saved != presets[0] {
		t.Fatal("bad request changed saved value")
	}
	if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	d := &app{}
	d.loadSettings(path)
	fallback := presets[1]
	fallback.AuthMode = "password"
	if d.saved != fallback || d.warning == "" {
		t.Fatal("invalid profile fallback")
	}
}

func TestBrowserModeConfig(t *testing.T) {
	raw, _ := json.Marshal(presets[1])
	for _, mode := range []string{"kiosk", "fullscreen", "", "windowed", "--other-flag"} {
		cfg, err := decodeSettings(strings.NewReader(strings.Replace(string(raw), "kiosk", mode, 1)))
		if mode == "kiosk" || mode == "fullscreen" {
			if err != nil || cfg.BrowserMode != mode {
				t.Fatal(mode, err)
			}
		} else if err == nil {
			t.Fatal("accepted invalid mode", mode)
		}
	}
}
