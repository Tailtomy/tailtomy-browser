package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileCLI(t *testing.T) {
	a := &app{path: filepath.Join(t.TempDir(), "stream.json"), controlKey: "test"}
	f, e := newFleet(a, "", presets[1])
	if e != nil {
		t.Fatal(e)
	}
	a.fleet = f
	a.show(view{State: "local"})
	call := func(want int, key, src string, args ...string) string {
		t.Helper()
		body, _ := json.Marshal(args)
		r := httptest.NewRequest("POST", origin+"/control?profile", strings.NewReader(string(body)))
		r.Header.Set("X-Control", key)
		r.Header.Set("Origin", src)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%v got %d, want %d", args, w.Code, want)
		}
		return strings.TrimSpace(w.Body.String())
	}
	call(403, "", "", "list")
	call(403, "test", origin, "list")
	call(400, "test", "", "delete", "main")
	call(409, "test", "", "delete", "main", "--yes")
	call(400, "test", "", "edit", "main", "--auto", "off", "--auto", "on")
	call(400, "test", "", "start", "../main")
	call(400, "test", "", "add", "bad\nname")
	call(400, "test", "", "edit", "main", "--fps", "15")
	id := call(200, "test", "", "add", "時計 2", "--auto", "off", "--offline", "on")
	if !screenID.MatchString(id) || id == "main" {
		t.Fatal("bad id")
	}
	call(409, "test", "", "add", "時計 2", "--auto", "off")
	call(200, "test", "", "edit", id, "--name", "Clock 2")
	if !strings.Contains(call(200, "test", "", "list"), id+"\tstopped\tfalse\ttrue\t\"Clock 2\"") {
		t.Fatal("partial edit")
	}
	f.runs[id] = &screenRun{stop: make(chan struct{})}
	call(409, "test", "", "start", id)
	call(409, "test", "", "delete", id, "--yes")
	call(200, "test", "", "stop", id)
	if !strings.Contains(call(200, "test", "", "list"), "stopping") {
		t.Fatal("not stopping")
	}
	delete(f.runs, id)
	call(200, "test", "", "delete", id, "--yes")
	if len(f.specs) != 1 {
		t.Fatal("delete")
	}
}
func TestProfileConfig(t *testing.T) {
	a := &app{path: filepath.Join(t.TempDir(), "stream.json")}
	data, err := os.ReadFile("profiles.example.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{"Offline", "Offlne"}, {"1368", "1369"}, {"Clock", "Main"}, {"Clock", ""}} {
		if err = os.WriteFile(filepath.Join(filepath.Dir(a.path), "profiles.json"), []byte(strings.Replace(string(data), pair[0], pair[1], 1)), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = newFleet(a, "", presets[1]); err == nil {
			t.Fatal("invalid profile accepted", pair)
		}
	}
	var specs []screenSpec
	if decodeProfiles(data, &specs) != nil || !validScreens(specs, presets[1]) || len(specs) != 2 || !specs[1].Offline || !specs[1].FixedResolution {
		t.Fatal("example")
	}
}

func TestShippedProfileDefaults(t *testing.T) {
	data, err := os.ReadFile("profiles.default.json")
	if err != nil {
		t.Fatal(err)
	}
	var specs []screenSpec
	f, err := newFleet(&app{path: filepath.Join(t.TempDir(), "stream.json")}, "", presets[1])
	if err != nil || decodeProfiles(data, &specs) != nil || len(specs) != 1 || specs[0] != f.specs[0] {
		t.Fatal("profile defaults differ")
	}
}
