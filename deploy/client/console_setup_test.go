package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTerminalConsent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stream.json")
	gui := &app{path: path}
	gui.initConsent()
	a := &app{path: path}
	a.initConsent()
	var out bytes.Buffer
	prompt := &terminal{out: &out}
	for _, answer := range []string{"y\n", "\n", "n\n", "yes\n", "y", ""} {
		prompt.in = bufio.NewReader(strings.NewReader(answer))
		if a.consoleConsent(prompt) == nil || !a.needsConsent() || consentSaved(path) {
			t.Fatal("unexpected acceptance")
		}
		prompt.interactive = true
	}
	for _, translate := range []func(string) string{func(s string) string { return s }, func(s string) string { return english[s] }} {
		text, e := noticeText(translate)
		if e != nil || !strings.Contains(text, "Tailtomy Browser") || strings.Count(text, "\n\n") != 2 {
			t.Fatal("notice", e)
		}
	}
	prompt.in = bufio.NewReader(strings.NewReader("Y\n"))
	if a.consoleConsent(prompt) != nil || a.needsConsent() {
		t.Fatal("interactive acceptance")
	}
	gui.refreshConsent()
	if gui.needsConsent() {
		t.Fatal("dashboard did not see accepted version")
	}
	if a.consoleConsent(&terminal{}) != nil {
		t.Fatal("unattended restart")
	}
	if e := os.WriteFile(filepath.Join(filepath.Dir(path), "consent.txt"), []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	a.initConsent()
	if a.consoleConsent(&terminal{}) == nil {
		t.Fatal("old acceptance")
	}
}
func TestConsoleSetupActions(t *testing.T) {
	var out bytes.Buffer
	a := &app{terminal: &terminal{bufio.NewReader(strings.NewReader("y\nn\ny\ny\ny\n")), &out, true}}
	for _, tc := range []struct {
		r  pcReport
		op string
	}{
		{pcReport{Step: "installWSL"}, "installWSL"},
		{pcReport{Step: "createUbuntu"}, "exit"},
		{pcReport{Step: "createUbuntu"}, "createUbuntu"},
		{pcReport{Packages: "test"}, "install"},
		{pcReport{Step: "software"}, "software"},
		{pcReport{Command: "print only"}, "exit"},
	} {
		x := a.setupAction(&tc.r)
		if x.Op != tc.op || x.Consent != (tc.op != "exit") {
			t.Fatal(x)
		}
	}
	if !strings.Contains(out.String(), "print only") {
		t.Fatal("missing manual command")
	}
}
func TestNoConsentCommands(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	for _, cmd := range [][]string{{"auth", "set"}, {"config", "apply", "--yes"}, {"consent", "--yes"}} {
		if e := runCLI(cmd); e == nil || !strings.Contains(e.Error(), "consent") {
			t.Fatalf("gate: %v", e)
		}
	}
	if files, e := os.ReadDir(dir); e != nil || len(files) != 0 {
		t.Fatal("unexpected files")
	}
}
