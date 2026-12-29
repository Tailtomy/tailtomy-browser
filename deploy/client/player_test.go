package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPlayerPersistence(t *testing.T) {
	dir := t.TempDir()
	p, e := openPlayer(dir)
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := playFiles.ReadFile("play/sample.json")
	var initial pack
	if decodeJSON(raw, &initial) != nil || !validPack(initial) {
		t.Fatal("sample")
	}
	url := "https://raw.githubusercontent.com/example/list/main/sample.json"
	if validFeed("https://127.0.0.1/abc.json") || !validFeed(url) || validFeed(url+"?secret") {
		t.Fatal("feed policy")
	}
	l, e := p.change(request{Op: "import", Pack: initial, URL: url, Auto: true})
	if e != nil {
		t.Fatal(e)
	}
	personal := json.RawMessage(`{"items":{},"counts":{"t:starter:daily|day|2026-12-01":1},"patch":{"t:starter:daily":{"title":"手動"}},"hide":{}}`)
	if _, e = p.change(request{Op: "write", Personal: personal}); e == nil {
		t.Fatal("stale write")
	}
	if _, e = p.change(request{Op: "write", Rev: l.Rev, Personal: personal}); e != nil {
		t.Fatal(e)
	}
	p.fetch = func(context.Context, string) (pack, error) { return pack{}, errors.New("offline") }
	if p.refresh(initial.ID, true) != nil {
		t.Fatal("offline")
	}
	l, _ = p.load()
	if l.Sources[0].Pack.Revision != 1 || !strings.Contains(l.Sources[0].Message, "失敗") {
		t.Fatal("offline handling")
	}
	p.fetch = func(context.Context, string) (pack, error) { initial.Revision = 2; return initial, nil }
	if p.refresh(initial.ID, true) != nil {
		t.Fatal("refresh")
	}
	p.close()
	p, e = openPlayer(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer p.close()
	l, _ = p.load()
	if l.Sources[0].Pack.Revision != 2 || !bytes.Equal(l.Personal, personal) {
		t.Fatal("lost progress")
	}
	l, e = p.change(request{Op: "rollback", ID: initial.ID, Rev: l.Rev})
	if e != nil || l.Sources[0].Auto || l.Sources[0].Pack.Revision != 1 {
		t.Fatal("rollback")
	}
	if nextUpdate(time.Date(2026, 2, 28, 8, 50, 0, 0, jst)).Day() != 1 {
		t.Fatal("schedule")
	}
	for _, raw := range []string{"https://site.example.org/#docs/3", "https://example.org/a?b=1&c=2#d", "http://127.0.0.1:18769/", "https://[::1]:8443/"} {
		initial.Items[0]["url"] = raw
		if !webAddress(raw) || !validPack(initial) {
			t.Errorf("valid bookmark rejected %q", raw)
		}
	}
	for _, raw := range []string{"javascript:void(0)", "file:///tmp/a", "data:text/plain,hi", "https://user:pass@example.org", "https:///missing", "http://a\\b", "https://x/\n", "https://x/" + strings.Repeat("a", 4096)} {
		initial.Items[0]["url"] = raw
		if webAddress(raw) || validPack(initial) {
			t.Error("invalid bookmark accepted")
		}
	}
}
func TestMotion(t *testing.T) {
	d := detector{}
	for i := 0; i < 10; i++ {
		v := make([]byte, 4096)
		if i%2 == 1 {
			for j := range v {
				v[j] = 60
			}
		}
		if _, stop := d.observe(v); stop {
			t.Fatal("moving")
		}
	}
	for i := 0; i < 20; i++ {
		v := bytes.Repeat([]byte{60}, 4096)
		if i%2 == 0 {
			clear(v[:16*64])
		}
		if _, stop := d.observe(v); stop != (i == 2) {
			t.Fatalf("stop at %d", i)
		}
	}
}
func TestPlayerProtection(t *testing.T) {
	p, e := openPlayer(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer p.close()
	a := &app{player: p, active: &settings{AuthMode: "password", UserID: "trial"}}
	a.credentials = &credential{UserID: "trial", Hash: derive("fake-password", nil)}
	h := a.displayProxy("fake", "cookie", func(string) bool { return false })
	for i, want := range []int{401, 200, 403, 200} {
		r := httptest.NewRequest("GET", gateway+"/play/data", nil)
		r.Header.Set("X-RBR-Play", "1")
		if i != 0 {
			r.SetBasicAuth("trial", "fake-password")
		}
		if i == 2 {
			r.Header.Set("Origin", "https://example.org")
		}
		if i == 3 {
			r.Header.Del("Authorization")
			r.Header.Set("Cookie", localCookie+"=cookie")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || strings.Contains(w.Body.String(), "Private") {
			t.Fatal(i, w.Code)
		}
	}
}
func TestMonitorAndBackup(t *testing.T) {
	dir := t.TempDir()
	p, e := openPlayer(dir)
	if e != nil {
		t.Fatal(e)
	}
	v := p.monitor.prefs
	v.Enabled = true
	if e = p.savePrefs(v); e != nil {
		t.Fatal(e)
	}
	p.setCapture(library{}.effective())
	samples := make(chan []byte)
	go p.collect(samples)
	for j := 0; j < 18; j++ {
		value := byte(100)
		if j < 10 && j%2 == 0 {
			value = 0
		}
		b, _ := json.Marshal(map[string]any{"interval": 5, "region": library{}.effective().Region, "points": bytes.Repeat([]byte{value}, 4096), "size": []int{808, 1368}, "capturedAt": (j + 1) * 5000, "png": []byte("test")})
		samples <- b
	}
	p.monitor.Lock()
	stop := p.monitor.prefs.Stop
	p.monitor.Unlock()
	if stop != 65000 {
		t.Fatal("stop time", stop)
	}
	l, _ := p.load()
	raw, _ := json.Marshal(l)
	if bytes.Contains(raw, []byte(v.Private)) || bytes.Contains(raw, []byte(v.Public)) {
		t.Fatal("backup leaked keys")
	}
	p.close()
	p, e = openPlayer(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer p.close()
	if !p.monitor.prefs.Enabled || p.monitor.prefs.Stop != stop || p.monitor.prefs.Public != v.Public || len(p.monitor.png) != 0 {
		t.Fatal("monitor restart")
	}
}
