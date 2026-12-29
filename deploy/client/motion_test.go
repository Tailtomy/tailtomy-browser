package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStreamSensors(t *testing.T) {
	const page = "<head><script type=module src='selkies-core.js'></script></head>"
	for _, path := range []string{"/", "/play/", "/api/websockets"} {
		r := &http.Response{Request: httptest.NewRequest("GET", path, nil), StatusCode: 200, Header: http.Header{"Content-Type": {"text/html; charset=utf-8"}}, Body: io.NopCloser(strings.NewReader(page))}
		if err := streamSensors(r); err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if path == "/" {
			if string(b) != "<head>"+noMotion+page[len("<head>"):] || r.ContentLength != int64(len(b)) || !strings.Contains(r.Header.Get("Permissions-Policy"), "gyroscope=()") {
				t.Fatal("motion guard missing")
			}
		} else if string(b) != page || r.Header.Get("Permissions-Policy") != "" {
			t.Fatal(path)
		}
	}
}
