package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConsentGate(t *testing.T) {
	dir := t.TempDir()
	a := &app{key: "test", path: filepath.Join(dir, "stream.json"), actions: make(chan action), done: make(chan struct{})}
	a.initConsent()
	request := func(method, path, key, site, body string, code int) string {
		t.Helper()
		r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		r.Header.Set("X-Panel", key)
		r.Header.Set("Origin", site)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s: got %d want %d", path, w.Code, code)
		}
		return w.Body.String()
	}
	if request("GET", "/", "", "", "", 200) != consentHTML {
		t.Fatal("missing consent")
	}
	for _, path := range []string{"/status", "/diagnostics", "/dashboard.js"} {
		request("GET", path, a.key, origin, "", 403)
	}
	for _, path := range []string{"/action", "/settings"} {
		request("POST", path, a.key, origin, `{"Op":"start","Consent":true}`, 403)
	}
	yes := `{"Version":"` + policyVersion + `","Accept":true}`
	request("POST", "/consent", "", origin, yes, 403)
	request("POST", "/consent", a.key, "https://example.org", yes, 403)
	request("POST", "/consent", a.key, origin, `{"Version":"old","Accept":true}`, 400)
	request("POST", "/consent", a.key, origin, `{}`, 400)
	a.path = ""
	request("POST", "/consent", a.key, origin, yes, 500)
	a.path = filepath.Join(dir, "stream.json")
	if !a.needsConsent() {
		t.Fatal("failed write unlocked panel")
	}
	go a.run()
	request("POST", "/consent", a.key, origin, strings.Replace(yes, "true", "false", 1), 202)
	select {
	case <-a.done:
	case <-time.After(time.Second):
		t.Fatal("decline did not quit")
	}
	a.initConsent()
	if !a.needsConsent() {
		t.Fatal("decline persisted")
	}
	request("POST", "/consent", a.key, origin, yes, 204)
	if request("GET", "/", "", "", "", 200) != html {
		t.Fatal("dashboard locked")
	}
	a.initConsent()
	if a.needsConsent() {
		t.Fatal("acceptance lost on restart")
	}
	if err := os.WriteFile(filepath.Join(dir, "consent.txt"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	a.initConsent()
	if !a.needsConsent() {
		t.Fatal("stale version accepted")
	}
}

func TestPolicyText(t *testing.T) {
	paragraphs := strings.Split(consentHTML, "<p>")
	if len(paragraphs) != 3 {
		t.Fatal("expected two notice paragraphs")
	}
	var ja, en []string
	for _, p := range paragraphs[1:] {
		text, _, ok := strings.Cut(p, "</p>")
		if !ok || text == "" || english[text] == "" {
			t.Fatal("missing notice or translation")
		}
		ja = append(ja, text)
		en = append(en, english[text])
	}
	for _, text := range []string{"ご利用にあたって", "上記の内容を確認し、同意します。", "終了する", "同意して始める"} {
		if !strings.Contains(consentHTML, text) || english[text] == "" {
			t.Fatal("missing consent label", text)
		}
	}
	for lang, lines := range map[string][]string{"": ja, ".en": en} {
		for _, file := range []string{"../../README" + lang + ".md", "../../RELEASE.md", "../linux/README" + lang + ".txt", "../windows/README" + lang + ".txt"} {
			b, err := os.ReadFile(file)
			if err != nil || !strings.Contains(string(b), strings.Join(lines, "\n\n")) {
				t.Fatal(file, "notice mismatch")
			}
		}
	}
}
