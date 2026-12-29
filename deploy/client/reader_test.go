package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadBookmark(t *testing.T) {
	const base = "https://site.example.org/"
	for index, tc := range []struct {
		address string
		ok      bool
	}{
		{base, true}, {base + "#home", true}, {base + "#article/123", true},
		{base + "#docs/123/3?mode=sample", true},
		{"https://example.org/a?b=1&c=2#part", true}, {"http://example.org:8080/z", true},
		{base + strings.Repeat("a", 4096-len(base)), true}, {base + strings.Repeat("a", 4097-len(base)), false},
		{"https://user@example.org/", false}, {"file:///tmp/test", false}, {"chrome://settings/", false},
		{"javascript:void(0)", false}, {base + "#home\n", false}, {"", false},
	} {
		r := newReader()
		url, err := r.current(context.Background(), func(id string) error {
			r.receive(`TAB {"id":"old","url":"https://site.example.org/#home"}`)
			data, _ := json.Marshal(map[string]string{"id": id, "url": tc.address})
			r.receive("TAB " + string(data))
			return nil
		})
		if (err == nil) != tc.ok || tc.ok && url != tc.address || !tc.ok && url != "" {
			t.Fatal("unexpected URL decision", index)
		}
	}
}
func TestReadRequiresRequest(t *testing.T) {
	calls := 0
	p := &player{currentURL: func(context.Context) (string, error) { calls++; return "https://site.example.org/#home", nil }}
	old := navigationEnabled()
	setSessionOnline(true)
	defer setSessionOnline(old)
	for _, valid := range []bool{false, true} {
		req := httptest.NewRequest("POST", "/play/data", strings.NewReader(`{"op":"current"}`))
		req.Header.Set("Content-Type", "application/json")
		if valid {
			req.Header.Set("X-RBR-Play", "1")
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(w, req)
		if valid && (w.Code != 200 || !strings.Contains(w.Body.String(), "#home") || calls != 1 || w.Header().Get("Cache-Control") != "no-store") {
			t.Fatal("missing reply")
		}
		if !valid && (w.Code != 403 || calls != 0) {
			t.Fatal("unrequested read")
		}
	}
}

func TestTabNavigationNeedsMatchingConfirmation(t *testing.T) {
	for _, opened := range []bool{false, true} {
		r := newReader()
		sends := 0
		_, err := r.exchange(context.Background(), true, func(id string) error {
			sends++
			r.receive(`TAB {"id":"earlier","opened":true}`)
			data, _ := json.Marshal(tabResponse{ID: id, Opened: opened})
			r.receive("TAB " + string(data))
			return nil
		})
		if (err == nil) != opened || sends != 1 {
			t.Fatal("unexpected navigation confirmation or retry")
		}
	}
}

func TestHistoryButtons(t *testing.T) {
	old := navigationEnabled()
	setSessionOnline(false)
	defer setSessionOnline(old)
	var calls []string
	p := &player{history: func(_ context.Context, direction string) error {
		calls = append(calls, direction)
		if direction == "forward" {
			return context.DeadlineExceeded
		}
		return nil
	}}
	for _, tc := range []struct {
		body string
		auth bool
		code int
	}{
		{`{"op":"back"}`, false, 403},
		{`{"op":"back","url":"https://example.org/"}`, true, 400},
		{`{"op":"back"}`, true, 200},
		{`{"op":"forward"}`, true, 400},
		{`{"op":"reload"}`, false, 403},
		{`{"op":"reload","url":"https://example.org/"}`, true, 400},
		{`{"op":"reload"}`, true, 200},
		{`{"op":"scrollLeft"}`, false, 403},
		{`{"op":"scrollRight","url":"https://example.org/"}`, true, 400},
		{`{"op":"scrollLeft"}`, true, 200},
		{`{"op":"scrollRight"}`, true, 200},
	} {
		req := httptest.NewRequest("POST", "/play/data", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		if tc.auth {
			req.Header.Set("X-RBR-Play", "1")
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(w, req)
		if w.Code != tc.code {
			t.Fatal(w.Code, tc.code)
		}
	}
	if strings.Join(calls, ",") != "back,forward,reload,scrollLeft,scrollRight" {
		t.Fatal(calls)
	}
}

func TestStreamLocation(t *testing.T) {
	old := navigationEnabled()
	setSessionOnline(true)
	defer setSessionOnline(old)
	for _, tc := range []struct {
		address string
		ok      bool
	}{
		{"example.org", true}, {"[::1]", true}, {"https://site.example.org/#article/1234", false},
		{"https://example.org/path", false}, {"example.org?key=value", false},
		{"https://site.example.org/#article/1?token=test", false},
		{"https://site.example.org.example.org/", false},
	} {
		p := &player{location: func(context.Context) (string, error) { return tc.address, nil }}
		req := httptest.NewRequest("POST", "/play/data", strings.NewReader(`{"op":"location"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-RBR-Play", "1")
		w := httptest.NewRecorder()
		p.ServeHTTP(w, req)
		var result map[string]string
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("bad location response")
		}
		expected := ""
		if tc.ok {
			expected = tc.address
		}
		if result["url"] != expected {
			t.Error("unexpected display value")
		}
	}
}
