package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	fixture := `{"Foreground":{"abc":{"TCP":{"18081":{"HTTPS":true}},"Web":{"host.example.ts.net:18081":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:18768"}}}}}}}`
	if endpoint([]byte(fixture)) != "https://host.example.ts.net:18081/" {
		t.Fatal("route")
	}
	for _, bad := range []string{"{}", strings.ReplaceAll(fixture, "18768", "18769"), strings.ReplaceAll(fixture, "HTTPS", "HTTP"), strings.ReplaceAll(fixture, "ts.net", "ts.net.attacker.test")} {
		if endpoint([]byte(bad)) != "" {
			t.Fatal("unexpected QR")
		}
	}
}
func TestPanel(t *testing.T) {
	a := &app{saved: presets[1], key: "fixture", actions: make(chan action, 5)}
	for _, c := range []struct {
		op, key, source, password string
		consent                   bool
		want                      int
	}{
		{"start", "fixture", origin, "", true, 202}, {"start", "fixture", origin, "short", true, 400}, {"share", "fixture", origin, "", false, 400},
		{"share", "", origin, "", true, 403}, {"share", "fixture", "https://other.example", "", true, 403}, {"share", "fixture", origin, "", true, 202}, {"stop", "fixture", origin, "", false, 202}, {"exit", "fixture", origin, "", false, 202},
	} {
		data, _ := json.Marshal(action{Op: c.op, Password: c.password, Consent: c.consent})
		r := httptest.NewRequest("POST", origin+"/action", strings.NewReader(string(data)))
		r.Header.Set("Origin", c.source)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Panel", c.key)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != c.want || w.Body.Len() != 0 {
			t.Errorf("%s got %d", c.op, w.Code)
		}
	}
	for _, path := range []string{"/status", "/action", "/session.py"} {
		r := httptest.NewRequest("GET", origin+path, nil)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal("unprotected endpoint")
		}
	}
}

func TestPrivateLauncherNavigation(t *testing.T) {
	a := &app{key: "fixture"}
	for path, code := range map[string]int{"/": 200, "/status": 403, "/action": 403} {
		r := httptest.NewRequest("GET", origin+path, nil)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		r.Header.Set("Sec-Fetch-Mode", "navigate")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != code || strings.Contains(w.Body.String(), a.key) {
			t.Fatal(path, w.Code)
		}
	}
}
