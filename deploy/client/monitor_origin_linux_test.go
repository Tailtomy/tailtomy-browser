package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTrialSubscribeOrigin(t *testing.T) {
	const source = "https://rbr-v10.test.ts.net"
	t.Setenv("RBR_TRIAL_ORIGIN", source)
	p, err := openPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	a := &app{player: p, active: &settings{AuthMode: "tailscale"}}
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"op": "subscribe", "sub": map[string]any{
		"endpoint": "https://web.push.apple.com/test-only", "keys": map[string]string{
			"auth":   base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
			"p256dh": base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())}}})
	for _, tc := range []struct {
		mode, origin, session string
		code                  int
	}{
		{"", source, "test", 403}, {"1", gateway, "test", 400}, {"1", source, "", 403}, {"1", "https://rbr-v10.other.ts.net", "test", 403}, {"1", "", "test", 403}, {"1", source, "test", 200},
	} {
		t.Setenv("RBR_TRIAL_TAILNET", tc.mode)
		h := a.displayProxy("", "test", func(string) bool { return false })
		r := httptest.NewRequest("POST", gateway+"/play/monitor", strings.NewReader(string(body)))
		r.AddCookie(&http.Cookie{Name: localCookie, Value: tc.session})
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-RBR-Play", "1")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("got %d expected %d", w.Code, tc.code)
		}
		if (p.monitor.prefs.Origin == source) != (tc.code == 200) {
			t.Fatal("unexpected subscription state")
		}
	}
}
