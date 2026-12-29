package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestStoredAuth(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stream.json")
	a := &app{key: "panel", actions: make(chan action, 1)}
	a.loadSettings(path)
	if a.saved.AuthMode != "tailscale" {
		t.Fatal("fresh install")
	}
	cfg := a.saved
	cfg.AuthMode = "password"
	cfg.AutoStart = true
	const pass = "test-password-only"
	post := func(key, p, repeat string, stop bool) int {
		b, _ := json.Marshal(map[string]any{"Settings": cfg, "Password": p, "Repeat": repeat, "EndSession": stop})
		req := httptest.NewRequest("POST", origin+"/configure", bytes.NewReader(b))
		req.Header.Set("X-Panel", key)
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		return w.Code
	}
	if post("", pass, pass, false) != 403 || post("panel", "", "", false) != 400 || post("panel", pass, "other", false) != 400 || post("panel", pass, pass, false) != 204 {
		t.Fatal("creation")
	}
	for _, name := range []string{path, credentialPath(path)} {
		b, err := os.ReadFile(name)
		if err != nil || bytes.Contains(b, []byte(pass)) {
			t.Fatal("storage")
		}
		if st, _ := os.Stat(name); runtime.GOOS != "windows" && st.Mode().Perm() != 0600 {
			t.Fatal("permissions")
		}
	}
	b := &app{}
	b.loadSettings(path)
	if _, ok := b.sessionSettings(true); !ok {
		t.Fatal("restart")
	}
	c, e := readCredential(path, cfg.UserID)
	if e != nil {
		t.Fatal(e)
	}
	if !(&verifier{cred: c}).check(cfg.UserID, pass) || (&verifier{cred: c}).check(cfg.UserID, "wrong-password") {
		t.Fatal("verification")
	}
	a.snapshot()
	if post("panel", pass, pass, false) != 409 || post("panel", pass, pass, true) != 202 || (<-a.actions).Op != "exit" {
		t.Fatal("rotation")
	}
	rotated, _ := readCredential(path, cfg.UserID)
	if bytes.Equal(rotated.Hash, c.Hash) {
		t.Fatal("salt reuse")
	}
	if err := os.Remove(credentialPath(path)); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.sessionSettings(true); ok {
		t.Fatal("missing credentials")
	}
}
func TestConsoleScope(t *testing.T) {
	a := &app{controlKey: "key", actions: make(chan action, 1), v: view{State: "shared"}}
	for _, tc := range []struct {
		op, key string
		want    int
	}{{"stop", "", 403}, {"share", "key", 400}, {"status", "key", 200}, {"stop", "key", 202}} {
		req := httptest.NewRequest("POST", origin+"/control?"+tc.op, nil)
		req.Header.Set("X-Control", tc.key)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatal(tc.op, w.Code)
		}
	}
	if (<-a.actions).Op != "stop" {
		t.Fatal("wrong action")
	}
}
