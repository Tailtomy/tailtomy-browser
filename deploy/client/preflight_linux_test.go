package main

import (
	"encoding/json"
	"os/user"
	"strings"
	"testing"
)

func TestLinuxSteps(t *testing.T) {
	f := linuxFacts{ubuntu: true, port: true}
	check := func(command string) {
		t.Helper()
		r := f.report()
		if r.Title == "" || r.Command != command || r.Step == "installWSL" {
			t.Fatal(r)
		}
	}
	check("bash ./setup-ubuntu.sh docker")
	f.cli = true
	check("")
	f.helper = true
	check("sudo apt install uidmap")
	f.maps = true
	check("")
	f.ids = true
	check("")
	f.session = true
	check("dockerd-rootless-setuptool.sh install")
	f.rootful = true
	check("")
	f.service = true
	check("systemctl --user start docker")
	f.reachable = true
	check("")
	f.rootless = true
	if f.report().Packages == "" {
		t.Fatal("missing image must require consent")
	}
	f.image = true
	if f.report().Title != "" {
		t.Fatal("GPU and Tailscale optional")
	}
	f.gpu = "blocked"
	if f.report().Step != "software" {
		t.Fatal("software fallback")
	}
	f.software = true
	if f.report().Title != "" {
		t.Fatal("software fallback blocked")
	}
	f.port = false
	check("ss -ltn 'sport = :18770'")
	f.root = true
	check("./tailtomy-browser")
	if !subordinate("sample:100000:65536", "sample", "1234") || !subordinate("1234:100000:65536", "sample", "1234") || subordinate("other:100000:65536\nsample:100000:3", "sample", "1234") {
		t.Fatal("subordinate ranges")
	}
}

func TestLinuxRecheckAndConsent(t *testing.T) {
	a := &app{actions: make(chan action, 5)}
	for _, x := range []action{{Op: "install", Consent: true}, {Op: "recheckPC"}, {Op: "install"}, {Op: "install", Consent: true}, {Op: "exit"}} {
		a.actions <- x
	}
	checks, pulls := 0, 0
	_, ok := a.setupLinux(func() linuxFacts {
		checks++
		return linuxFacts{ubuntu: true, port: true, rootless: checks > 1, image: pulls > 0}
	}, func() error { pulls++; return nil })
	if !ok || checks != 3 || pulls != 1 || a.pc.Title != "" {
		t.Fatal(ok, checks, pulls)
	}
}

func TestLinuxOperator(t *testing.T) {
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	mine, _ := json.Marshal(map[string]any{"OperatorUser": u.Username, "WantRunning": true})
	for _, tc := range []struct {
		prefs     string
		ok, offer bool
	}{
		{string(mine), true, false}, {`{"WantRunning":true}`, false, true}, {`{"OperatorUser":"other-identity","WantRunning":true}`, false, false}, {"{}", false, false}, {"invalid", false, false},
	} {
		rows := linuxSharing([]check{{OK: true}}, func(args ...string) ([]byte, error) {
			if strings.Join(args, " ") != "debug prefs" {
				t.Fatal(args)
			}
			return []byte(tc.prefs), nil
		})
		last := rows[len(rows)-1]
		if last.OK != tc.ok || (last.Command != "") != tc.offer || strings.Contains(last.Detail, "other-identity") {
			t.Fatal(last)
		}
	}
	rows := linuxSharing([]check{{Missing: true}}, nil)
	if rows[0].Command != "bash ./setup-ubuntu.sh tailscale" {
		t.Fatal("no install step")
	}
}
