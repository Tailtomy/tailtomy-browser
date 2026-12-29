package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func TestUbuntuVersion(t *testing.T) {
	for _, tc := range []struct{ list, want string }{
		{"  NAME STATE VERSION\r\n* Ubuntu-24.04    停止中    2\r\n", "2"},
		{"* Ubuntu Running 2\n  Ubuntu-24.04 Stopped 1", "1"},
		{"* Ubuntu-24.04-test Running 2", ""},
		{"Ubuntu-24.04", "?"},
		{"", ""},
	} {
		var b strings.Builder
		for _, u := range utf16.Encode([]rune(tc.list)) {
			binary.Write(&b, binary.LittleEndian, u)
		}
		for _, s := range []string{tc.list, b.String(), "\xff\xfe" + b.String()} {
			if got := ubuntuVersion(s); got != tc.want {
				t.Errorf("got %q want %q for %q", got, tc.want, tc.list)
			}
		}
	}
}

func TestPCReport(t *testing.T) {
	yes, no := true, false
	base := pcFacts{Build: 26300, Product: 1, Arch: 9, Hypervisor: &yes, Firmware: &no, Ubuntu: "2", User: "private_user", PackagesOK: true}
	for _, tc := range []struct {
		name                     string
		adjust                   func(*pcFacts)
		title, command, packages string
	}{
		{"existing", func(f *pcFacts) { f.Pending = true }, "", "", ""},
		{"no Windows facts", func(f *pcFacts) { f.Build = 0 }, "", "", ""},
		{"unsupported", func(f *pcFacts) { f.Arch = 12 }, "対応", "", ""},
		{"firmware", func(f *pcFacts) { f.Hypervisor = &no; f.Ubuntu = "" }, "CPU", "", ""},
		{"no WSL", func(f *pcFacts) { f.Ubuntu = "" }, "WSL 2 を準備", "", ""},
		{"restart", func(f *pcFacts) { f.Ubuntu = ""; f.Pending = true }, "Windowsの再起動", "", ""},
		{"missing distro", func(f *pcFacts) { f.WSL = true; f.Ubuntu = ""; f.Listed = true; f.WSLVersion = "2.4.10" }, "専用 Ubuntu を作成", "", ""},
		{"unavailable list", func(f *pcFacts) { f.WSL = true; f.Ubuntu = "" }, "WSL の登録", "wsl --list --verbose", ""},
		{"WSL1", func(f *pcFacts) { f.Ubuntu = "1" }, "WSL 2 が必要", "wsl --list --verbose", ""},
		{"root", func(f *pcFacts) { f.User = "root" }, "Ubuntu の初期", "wsl -d Ubuntu-24.04", ""},
		{"bad user", func(f *pcFacts) { f.User = "" }, "Ubuntu の初期", "wsl -d Ubuntu-24.04", ""},
		{"failed check", func(f *pcFacts) { f.PackagesOK = false }, "Ubuntu の環境", "wsl -d Ubuntu-24.04", ""},
		{"blocked install", func(f *pcFacts) { f.Ports = "18768"; f.Packages = "wget" }, "配信用ポート", "", ""},
		{"install", func(f *pcFacts) { f.Packages = "wget iproute2" }, "配信ソフト", "", "wget iproute2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := base
			tc.adjust(&f)
			r := f.report()
			if (r.Title == "") != (tc.title == "") || !strings.HasPrefix(r.Title, tc.title) || r.Command != tc.command || r.Packages != tc.packages {
				t.Fatal(r)
			}
			data, _ := json.Marshal(r)
			if strings.Contains(string(data), base.User) {
				t.Fatal("user name leaked")
			}
			if tc.name == "existing" && !r.Checks[3].OK {
				t.Fatal("hypervisor ignored")
			}
		})
	}
}

func TestPCSetupConsentAndRetry(t *testing.T) {
	a := &app{actions: make(chan action)}
	done := make(chan bool, 1)
	calls := 0
	checks := 0
	go func() {
		user, ok := a.setupPC(func() pcFacts {
			checks++
			if checks == 1 {
				return pcFacts{}
			}
			f := pcFacts{Ubuntu: "2", User: "tester", PackagesOK: true}
			if calls < 2 {
				f.Packages = "wget"
			}
			return f
		}, func() error {
			calls++
			if calls == 1 {
				return errors.New("private error")
			}
			return nil
		}, func(string) string { panic("unexpected provision") })
		done <- ok && user == "tester"
	}()
	send := func(x action) {
		select {
		case a.actions <- x:
		case <-time.After(time.Second):
			t.Fatal("setup unavailable")
		}
	}
	send(action{Op: "install", Consent: true}) // Not a package step.
	send(action{Op: "recheckPC"})
	send(action{Op: "install"}) // Missing consent.
	send(action{Op: "install", Consent: true})
	send(action{Op: "start"}) // Still waiting after failed install.
	if got := a.status(); got.State != "preflight" || got.PC.Title != "ソフトの追加が完了していません" {
		t.Fatal(got.PC)
	}
	send(action{Op: "install", Consent: true})
	select {
	case ok := <-done:
		if !ok || calls != 2 || checks != 4 {
			t.Fatal(ok, calls, checks)
		}
	case <-time.After(time.Second):
		t.Fatal("setup did not finish")
	}
}

func TestWSLMinimumForNewUbuntu(t *testing.T) {
	for _, tc := range []struct{ output, version, command string }{
		{"WSL バージョン: 3.0.5.0\r\nカーネル バージョン: 6.18.58.1", "3.0.5.0", ""},
		{"WSL version: 2.4.10.0", "2.4.10.0", ""},
		{"WSL 版本： 2.10.0", "2.10.0", ""},
		{"WSL version: 2.4.9.0\nWSLg version: 9.0.0", "2.4.9.0", "wsl --update"},
		{"WSL version: 1.9.20", "1.9.20", "wsl --update"},
		{"WSLg version: 1.0.79\nWindows version: 10.0.26300.10251", "", "wsl --version"},
		{"", "", "wsl --version"},
	} {
		var raw strings.Builder
		for _, u := range utf16.Encode([]rune(tc.output)) {
			binary.Write(&raw, binary.LittleEndian, u)
		}
		for _, s := range []string{tc.output, raw.String()} {
			v := wslPackageVersion(s)
			r := pcFacts{WSL: true, Listed: true, WSLVersion: v, Pending: true}.report()
			if v != tc.version || r.Command != tc.command || (r.Step == "createUbuntu") != (tc.command == "") {
				t.Fatalf("%q: %q %+v", tc.output, v, r)
			}
		}
	}
}
