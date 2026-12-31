package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileRegistry(t *testing.T) {
	a := &app{path: filepath.Join(t.TempDir(), "stream.json"), key: "panel"}
	f, e := newFleet(a, "", presets[0])
	if e != nil || len(f.specs) != 1 || !f.specs[0].Auto || f.specs[0].ID != "main" {
		t.Fatal("legacy default")
	}
	a.fleet = f
	a.show(view{State: "local"})
	body := `{"Op":"add","Name":"Clock","Offline":true}`
	post := func(key, src string) int {
		r := httptest.NewRequest("POST", origin+"/profiles", strings.NewReader(body))
		r.Header.Set("Origin", src)
		r.Header.Set("X-Panel", key)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w.Code
	}
	if post("", origin) != 403 || post(a.key, "https://invalid.example") != 403 || post(a.key, origin) != 204 || post(a.key, origin) != 409 {
		t.Fatal("admin guard or duplicate")
	}
	f, e = newFleet(a, "", presets[0])
	if e != nil || len(f.specs) != 2 {
		t.Fatal("reload")
	}
	x := f.specs[1]
	if x.Width != 0 || x.Height != 0 || x.FixedResolution {
		t.Fatal("new profile should resize automatically")
	}
	a.fleet = f
	body = `{"Op":"edit","ID":"` + x.ID + `","Name":"Clock","FPS":30}`
	if post(a.key, origin) != 400 {
		t.Fatal("profile FPS should be rejected")
	}
	body = `{"Op":"edit","ID":"` + x.ID + `","Name":"Clock","FixedResolution":true}`
	if post(a.key, origin) != 400 {
		t.Fatal("fixed resolution must be file-only")
	}
	f.specs[1].Width, f.specs[1].Height, f.specs[1].FixedResolution = 1368, 808, true
	body = `{"Op":"edit","ID":"` + x.ID + `","Name":"Updated","Offline":true}`
	if post(a.key, origin) != 204 {
		t.Fatal("edit")
	}
	f, e = newFleet(a, "", presets[0])
	if e != nil {
		t.Fatal(e)
	}
	x = f.specs[1]
	if !x.FixedResolution || x.config(presets[1]).FPS != 60 || x.Name != "Updated" {
		t.Fatal("preserve fixed resolution on edit")
	}
	base := presets[0]
	base.Online = true
	if c := x.config(base); c.Online || c.Width != 1368 || c.Height != 808 || c.StartURL != "" || x.Auto {
		t.Fatal("override")
	}
	if validScreens([]screenSpec{{ID: "../main", Name: "no"}}, base) || validScreens([]screenSpec{x, x}, base) {
		t.Fatal("unsafe ID")
	}
	if f.changeLocked("delete", x) != nil || f.changeLocked("delete", f.specs[0]) == nil {
		t.Fatal("keep one")
	}
}
func TestProfileDispatch(t *testing.T) {
	const second = "aa00112233445566"
	f := &screenFleet{specs: []screenSpec{{ID: "main", Name: "Main"}, {ID: second, Name: "Second"}}, runs: map[string]*screenRun{}}
	for _, s := range f.specs {
		f.runs[s.ID] = &screenRun{stop: make(chan struct{}), handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(s.Name + r.URL.Path)) })}
	}
	get := func(path string, code int, want string) {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("X-RBR-Play", "1")
		w := httptest.NewRecorder()
		f.ServeHTTP(w, r)
		if w.Code != code || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s %d %s", path, w.Code, w.Body.String())
		}
	}
	get("/play/data", 200, "Main/play/data")
	get("/play/p/"+second+"/data", 200, "Second/play/data")
	get("/s/"+second+"/api/websockets", 200, "Second/api/websockets")
	get("/profiles", 404, "")
	get("/play/screens", 200, "Second")
	f.runs["main"].halt()
	get("/play/screens", 200, `[{"ID":"aa00112233445566","Name":"Second"}]`)
	get("/play/data", 404, "")
	get("/play/", 302, second)
	get("/play/p/"+second+"/monitor", 200, "Second/play/monitor")
	f.runs[second].halt()
	get("/play/", 200, "No active profiles")
	get("/play/screens", 200, "[]")
}

func TestFixedProfileDimensions(t *testing.T) {
	for _, size := range []struct {
		w, h   int
		screen string
	}{{808, 1368, "808x1368x24"}, {1368, 808, "1368x808x24"}} {
		cfg := screenSpec{ID: "aa00112233445566", Width: size.w, Height: size.h}.config(presets[0])
		if cfg.screen() != size.screen {
			t.Fatal("unexpected host framebuffer", cfg.screen())
		}
	}
	js, err := playFiles.ReadFile("play/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"setManualResolution", "resetResolutionToWindow"} {
		if strings.Contains(string(js), command) {
			t.Fatal("player must not resize the host", command)
		}
	}
}

func TestResolutionPerProfile(t *testing.T) {
	for _, fixed := range []bool{false, true} {
		s := screenSpec{ID: "main", FixedResolution: fixed}
		cfg := s.config(presets[0])
		if cfg.FixedResolution != fixed || cfg.Width != 808 || cfg.Height != 1368 {
			t.Fatal("profile resolution mode")
		}
		if (screenSpec{ID: "aa00112233445566"}).config(cfg).FixedResolution {
			t.Fatal("resolution mode leaked into another profile")
		}
	}
}

func TestLegacyFPSIgnored(t *testing.T) {
	dir := t.TempDir()
	a := &app{path: filepath.Join(dir, "stream.json")}
	if err := os.WriteFile(filepath.Join(dir, "profiles.json"), []byte(`[{"ID":"main","Name":"Main","FPS":30}]`), 0600); err != nil {
		t.Fatal(err)
	}
	fleet, err := newFleet(a, "", presets[1])
	if err != nil {
		t.Fatal(err)
	}
	for _, cfg := range presets {
		if fleet.specs[0].config(cfg).FPS != cfg.FPS {
			t.Fatal("legacy FPS overrides common setting")
		}
	}
}
