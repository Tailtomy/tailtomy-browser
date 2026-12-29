package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStartupSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stream.json")
	a := &app{key: "test"}
	a.loadSettings(path)
	if !a.saved.OpenDashboard || a.saved.Online || a.saved.AutoStart || a.saved.AutoShare {
		t.Fatal("defaults")
	}
	for _, p := range presets {
		for mask := 0; mask < 16; mask++ {
			s := p
			s.AuthMode = "tailscale"
			s.AutoStart = mask&1 != 0
			s.AutoShare = mask&2 != 0
			s.OpenDashboard = mask&4 != 0
			s.Online = mask&8 != 0
			body, _ := json.Marshal(s)
			r := httptest.NewRequest("POST", origin+"/settings", strings.NewReader(string(body)))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Origin", origin)
			r.Header.Set("X-Panel", a.key)
			w := httptest.NewRecorder()
			a.ServeHTTP(w, r)
			b := &app{}
			b.loadSettings(path)
			if w.Code != 204 || b.saved != s || a.saved != s {
				t.Fatal("round trip", mask)
			}
			_, started := b.sessionSettings(true)
			if started != s.AutoStart || (b.active != nil) != started {
				t.Fatal("startup", mask)
			}
			s.AuthMode = "password"
			b.saved = s
			if _, ok := b.sessionSettings(true); ok {
				t.Fatal("password bypass")
			}
		}
	}
}
func TestAutoShareRequirements(t *testing.T) {
	rows := []check{{Label: "PC", OK: true}, {Label: "スマホ"}, {Label: "MagicDNS", OK: true}, {Label: "HTTPS", OK: true}, {Label: "Serve", OK: true}, {Label: "Serve 操作権限", OK: true}}
	if !readyToShare(rows) || readyToShare(nil) {
		t.Fatal("phone must be optional")
	}
	for i, r := range rows {
		if !r.OK {
			continue
		}
		rows[i].OK = false
		if readyToShare(rows) {
			t.Fatal("missing", r.Label)
		}
		rows[i].OK = true
	}
}
func TestOfflineOutput(t *testing.T) {
	rules := windowsRules(nil, false)
	if strings.Contains(rules, "eth0") || strings.Contains(rules, "--dport") || !strings.Contains(rules, "-P OUTPUT DROP") || !strings.Contains(rules, "ip6tables") {
		t.Fatal(rules)
	}
	if windowsRules(nil, true) != networkRules(nil, true) {
		t.Fatal("online isolation")
	}
}

func TestStreamExample(t *testing.T) {
	f, err := os.Open("stream.example.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s, err := decodeSettings(f)
	if err != nil || s != presets[1] {
		t.Fatalf("example differs from defaults: %+v, %v", s, err)
	}
}
