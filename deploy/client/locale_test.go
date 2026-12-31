package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestLocalizedResources(t *testing.T) {
	panel := &app{key: "test"}
	p := &player{}
	for _, path := range []string{"/dashboard.js", "/play/app.js", "/tailscale-guide?lang=en", "/play/sample.en.json", "/play/sample.json"} {
		req := httptest.NewRequest("GET", origin+path, nil)
		rec := httptest.NewRecorder()
		if strings.HasPrefix(path, "/play/") {
			p.ServeHTTP(rec, req)
		} else {
			panel.ServeHTTP(rec, req)
		}
		if rec.Code != 200 {
			t.Fatal(path, rec.Code)
		}
		body := rec.Body.String()
		switch {
		case strings.HasSuffix(path, ".js"):
			if !strings.HasPrefix(body, localeScript) || !strings.Contains(body, "navigator.language") {
				t.Fatal(path)
			}
		case strings.HasSuffix(path, ".json"):
			var sample pack
			if json.Unmarshal(rec.Body.Bytes(), &sample) != nil || !validPack(sample) || strings.Contains(path, ".en.") != (sample.ID == "starter-en") {
				t.Fatal(path)
			}
		default:
			if !strings.Contains(body, `lang="en"`) || !strings.Contains(body, "Enable HTTPS") {
				t.Fatal(path)
			}
		}
	}
}

func TestTranslationCoverage(t *testing.T) {
	calls := regexp.MustCompile(`tr\('([^']*)'\)`)
	for _, name := range []string{"play/app.js", "dashboard.js"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range calls.FindAllStringSubmatch(string(b), -1) {
			key := strings.TrimSpace(strings.TrimSuffix(match[1], `\n`))
			if english[key] == "" {
				t.Errorf("%s missing %q", name, key)
			}
		}
	}
	for k, v := range english {
		if strings.ContainsAny(v, "<>") {
			t.Errorf("unexpected markup in %q", k)
		}
	}
}

func TestLanguageButtonStyles(t *testing.T) {
	w := httptest.NewRecorder()
	(&player{}).ServeHTTP(w, httptest.NewRequest("GET", "/play/style.css", nil))
	for name, page := range map[string]string{"dashboard": html, "consent": consentHTML, "player": w.Body.String()} {
		if languageCSS == "" || !strings.Contains(page, languageCSS) {
			t.Errorf("%s missing language control styles", name)
		}
	}
}
