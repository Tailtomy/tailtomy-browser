package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDiagnostics(t *testing.T) {
	const running = `{"BackendState":"Running","CurrentTailnet":{"MagicDNSEnabled":true},"CertDomains":["private"],"Peer":{"private":{"Online":true,"OS":"iOS"}}}`
	const dedicated = `{"TCP":{"443":{"HTTPS":true}},"Web":{"private.example.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:18771"}}}}}`
	for _, tc := range []struct {
		name, status, serve string
		special, shared     bool
		bad                 int
	}{
		{"missing", "", "", false, false, 1},
		{"login", `{"BackendState":"NeedsLogin"}`, "", false, false, 1},
		{"approval", `{"BackendState":"NeedsMachineAuth"}`, "", false, false, 1},
		{"partial", `{"BackendState":"Running"}`, "{}", false, false, 3},
		{"ready", running, "{}", false, false, 0},
		{"conflict", running, dedicated, false, false, 1},
		{"dedicated", running, dedicated, true, false, 0},
		{"missing dedicated", running, "{}", true, false, 1},
		{"shared", running, strings.NewReplacer("443", "18081", "18771", "18770").Replace(dedicated), false, true, 0},
		{"invalid", running, "private", false, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := inspectTS(func(args ...string) ([]byte, error) {
				switch strings.Join(args, " ") {
				case "status --json":
					if tc.status == "" {
						return nil, os.ErrNotExist
					}
					return []byte(tc.status), nil
				case "serve status --json":
					return []byte(tc.serve), nil
				default:
					t.Fatal("unexpected command")
					return nil, nil
				}
			}, tc.special, tc.shared)
			b, _ := json.Marshal(rows)
			if strings.Contains(string(b), "private") {
				t.Fatal("leaked identity")
			}
			n := 0
			for _, r := range rows {
				if !r.OK {
					n++
				}
			}
			if n != tc.bad || len(rows) == 0 {
				t.Fatal(rows)
			}
		})
	}
}
func TestDiagnosticAccess(t *testing.T) {
	a := &app{key: "private"}
	for path, code := range map[string]int{"/diagnostics": 403, "/tailscale-guide": 200} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", origin+path, nil))
		if w.Code != code {
			t.Fatal(path, w.Code)
		}
	}
}

func TestHTTPSSetupHint(t *testing.T) {
	for _, tc := range []struct {
		status string
		want   bool
	}{
		{`{"BackendState":"Running","CurrentTailnet":{"MagicDNSEnabled":true}}`, true},
		{`{"BackendState":"Running","CertDomains":["private"]}`, false},
		{`{"BackendState":"NeedsLogin"}`, false},
	} {
		rows := inspectTS(func(args ...string) ([]byte, error) {
			if args[0] == "serve" {
				return []byte("{}"), nil
			}
			return []byte(tc.status), nil
		}, false, false)
		hint := false
		for _, row := range rows {
			hint = hint || row.NeedsHTTPS
		}
		if hint != tc.want {
			t.Fatal(rows)
		}
	}
}
