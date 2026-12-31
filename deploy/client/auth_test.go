package main

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stream.json")
	old := `{"Width":808,"Height":1368,"FPS":30,"Mbps":3,"Scale":100,"Codec":"h264enc","Encoding":"cpu","Audio":false}`
	if err := os.WriteFile(path, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	a := &app{}
	a.loadSettings(path)
	legacy := presets[0]
	legacy.Audio = false
	legacy.Encoding = "cpu"
	legacy.AuthMode = "password"
	if a.saved != legacy {
		t.Fatal("v7 migration")
	}
	cfg := a.snapshot()
	for _, id := range []string{"", "x:y", "bad id", "bad\nid", strings.Repeat("x", 65)} {
		cfg.UserID = id
		if cfg.valid() {
			t.Fatal("invalid id accepted")
		}
	}
	cfg.UserID = "test.user-01"
	cfg.AuthMode = "invalid"
	if a.saveSettings(cfg) == nil {
		t.Fatal("invalid mode")
	}
	for _, mode := range []string{"password", "tailscale"} {
		cfg.AuthMode = mode
		if err := a.saveSettings(cfg); err != nil {
			t.Fatal(err)
		}
		b := &app{}
		b.loadSettings(path)
		if b.saved != cfg || *a.active != legacy {
			t.Fatal("settings mismatch")
		}
	}
	if !validPassword("tailscale", "") || validPassword("password", "") || validPassword("tailscale", "secret-sample") {
		t.Fatal("password validation")
	}
}
func TestServicePeer(t *testing.T) {
	b := make([]byte, 28)
	binary.LittleEndian.PutUint32(b, 1)
	b[4] = 5
	copy(b[8:], []byte{127, 0, 0, 1})
	copy(b[16:], b[8:12])
	binary.BigEndian.PutUint16(b[12:], 49151)
	binary.BigEndian.PutUint16(b[20:], 18770)
	binary.LittleEndian.PutUint32(b[24:], 12345)
	if !serviceConnection(b, 49151, 12345) || serviceConnection(b, 49152, 12345) || serviceConnection(b, 49151, 1) || serviceConnection(b[:27], 49151, 12345) {
		t.Fatal("service validation")
	}
}
func TestGateDenied(t *testing.T) {
	a := &app{v: view{State: "shared", URL: "https://pc.test.ts.net:18081/"}}
	for _, dest := range []string{gateway, "https://pc.test.ts.net:18081", "https://unrelated.test"} {
		r := httptest.NewRequest("GET", dest+"/", nil)
		r.Header.Set("Tailscale-User-Login", "untrusted")
		w := httptest.NewRecorder()
		a.displayProxy("test", "random-cookie", func(string) bool { return false }).ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("accepted untrusted request %d", w.Code)
		}
	}
	r := httptest.NewRequest("GET", gateway+"/", nil)
	r.Header.Set("Origin", "https://example.invalid")
	r.AddCookie(&http.Cookie{Name: localCookie, Value: "random-cookie"})
	w := httptest.NewRecorder()
	a.displayProxy("test", "random-cookie", func(string) bool { return true }).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("untrusted origin")
	}
}

func TestPlayerEntryResponse(t *testing.T) {
	const site = "https://pc.example.ts.net:18081/"
	for _, tc := range []struct {
		mode     string
		peer     bool
		code     int
		contains string
	}{
		{"password", true, 401, "配信用"},
		{"tailscale", false, 403, "中継元"},
		{"tailscale", true, 200, "データを読み込んでいます"},
	} {
		a := &app{active: &settings{AuthMode: tc.mode, UserID: "fixture"}, player: &player{}, v: view{State: "shared", URL: site}}
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", site+"play/?private-value", nil)
		a.displayProxy("sample", "cookie", func(string) bool { return tc.peer }).ServeHTTP(w, r)
		if w.Code != tc.code || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") || !strings.Contains(w.Body.String(), tc.contains) || strings.Contains(w.Body.String(), "private-value") || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(tc, w.Code)
		}
		if (w.Header().Get("WWW-Authenticate") != "") != (w.Code == 401) {
			t.Fatal("challenge")
		}
	}
}

func TestTailscaleChildIdentity(t *testing.T) {
	for _, tc := range []struct {
		svc, owner, parent uint32
		image              string
		ok                 bool
	}{
		{42, 53, 42, "tailscaled.exe", true},
		{42, 53, 12, "tailscaled.exe", false},
		{42, 53, 42, "other.exe", false},
		{42, 0, 42, "tailscaled.exe", false},
		{0, 53, 0, "tailscaled.exe", false},
	} {
		if serviceChild(tc.svc, tc.owner, tc.parent, tc.image) != tc.ok {
			t.Fatal(tc)
		}
	}
}
