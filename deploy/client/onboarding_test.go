package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInstallerSource(t *testing.T) {
	for _, name := range []string{"tailscale-setup-1.106.6-amd64.msi", "../other.msi", "tailscale-setup-1.2.3-arm64.msi", "https://example.org/file", "tailscale-setup-1.2.3-amd64.msi?x"} {
		u := tsInstallerURL(strings.NewReader(`{"MSIs":{"amd64":"` + name + `"}}`))
		if name == "tailscale-setup-1.106.6-amd64.msi" {
			if u != tsStable+name {
				t.Fatal(u)
			}
		} else if u != "" {
			t.Fatal(u)
		}
	}
}

func TestTailscaleInstallConsent(t *testing.T) {
	a := &app{v: view{State: "setup"}}
	old := installTailscale
	defer func() { installTailscale = old }()
	done := make(chan struct{})
	installTailscale = func() string { <-done; return "done" }
	request := func(consent bool, want int) {
		w := httptest.NewRecorder()
		a.installRequest(w, action{Consent: consent})
		if w.Code != want {
			t.Fatal(w.Code)
		}
	}
	request(false, 409)
	a.show(view{State: "shared"})
	request(true, 409)
	a.show(view{State: "local"})
	request(true, 202)
	request(true, 409)
	close(done)
	for i := 0; i < 100; i++ {
		if a.status().TS.Message == "done" {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("installer did not finish")
}

func TestProvisionFlow(t *testing.T) {
	a := &app{actions: make(chan action)}
	done := make(chan bool, 1)
	go func() {
		stage := 0
		user, ok := a.setupPC(func() pcFacts {
			switch stage {
			case 0:
				return pcFacts{}
			case 1:
				return pcFacts{WSL: true, Listed: true, WSLVersion: "3.0.5.0"}
			default:
				return pcFacts{Ubuntu: "2", Dedicated: true, User: "rbr", PackagesOK: true}
			}
		}, func() error { panic("unexpected install") }, func(step string) string {
			if step != []string{"installWSL", "createUbuntu"}[stage] {
				panic("wrong step")
			}
			stage++
			return ""
		})
		done <- ok && user == "rbr" && stage == 2
	}()
	for _, x := range []action{{Op: "installWSL"}, {Op: "createUbuntu", Consent: true}, {Op: "installWSL", Consent: true}, {Op: "installWSL", Consent: true}, {Op: "createUbuntu", Consent: true}} {
		select {
		case a.actions <- x:
		case <-time.After(time.Second):
			t.Fatal(x.Op)
		}
	}
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("provision")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}
func TestNoInstallOnConflict(t *testing.T) {
	for _, f := range []pcFacts{{Pending: true}, {Conflict: true}, {WSL: true, Listed: true, WSLVersion: "2.4.9"}, {Ubuntu: "1"}, {Ubuntu: "2", User: "root"}, {Ubuntu: "2", User: "owner", PackagesOK: true}} {
		r := f.report()
		if r.Step != "" {
			t.Fatal(r.Step)
		}
	}
}
