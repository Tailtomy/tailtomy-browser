package main

import (
	"bufio"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"golang.org/x/term"
)

var cliOnly string
var restartOption = regexp.MustCompile(`^--?(headless|software|gpu=(auto|/dev/dri/renderD[0-9]+))$`)

const usage = "consent | setup | start [--share] | auth set | status | share stop | stop | config apply --yes | profile help | update check | update apply --yes"

func msg(ja, en string) string {
	if nativeJapanese() {
		return ja
	}
	return en
}
func controlFile(path string) string { return filepath.Join(filepath.Dir(path), "control.key") }
func (a *app) enableControl() func() {
	k, e := randomSecret()
	if e != nil || privateWrite(controlFile(a.path), []byte(k)) != nil {
		return func() {}
	}
	a.controlKey = k
	return func() { os.Remove(controlFile(a.path)) }
}

// A separate, per-launch capability. It cannot open the panel or start sharing.
func (a *app) controlRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.Header.Get("Origin") != "" || a.controlKey == "" || subtle.ConstantTimeCompare([]byte(a.controlKey), []byte(r.Header.Get("X-Control"))) != 1 {
		w.WriteHeader(403)
		return
	}
	op := r.URL.RawQuery
	state := a.current().State
	switch op {
	case "update-dir":
		dir, e := installDir()
		if e != nil {
			w.WriteHeader(409)
			return
		}
		fmt.Fprint(w, dir)
		return
	case "update-apply":
		a.updateRequest(w, r, true)
		return
	case "profile":
		a.profileControl(w, r)
		return
	case "options":
		for i, arg := range os.Args[1:] {
			if (arg == "--gpu" || arg == "-gpu") && i+2 < len(os.Args) {
				arg += "=" + os.Args[i+2]
			}
			if restartOption.MatchString(arg) {
				fmt.Fprintln(w, arg)
			}
		}
		return
	case "status":
		if a.needsConsent() {
			state = "consent"
		}
		fmt.Fprint(w, state)
		return
	case "stop":
		if state != "shared" && state != "waiting" {
			w.WriteHeader(409)
			return
		}
	case "exit":
	default:
		w.WriteHeader(400)
		return
	}
	select {
	case a.actions <- action{Op: op}:
		w.WriteHeader(202)
	case <-time.After(2 * time.Second):
		w.WriteHeader(409)
	}
}
func control(key, op string) (string, error) {
	return controlBody(key, op, nil)
}
func controlBody(key, op string, body io.Reader) (string, error) {
	c := http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if op == "update-apply" {
		c.Timeout = 215 * time.Second
	}
	r, _ := http.NewRequest("POST", origin+"/control?"+op, body)
	r.Header.Set("X-Control", key)
	resp, e := c.Do(r)
	if e != nil {
		return "", e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 202 {
		return "", errors.New("control refused")
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return string(b), e
}
func setupCredential(path string) error {
	// Serialize against any running instance, including an older release.
	l, e := net.Listen("tcp", host)
	if e != nil {
		return errors.New(msg("先にアプリを終了してください。", "Stop the app first."))
	}
	defer l.Close()
	a := &app{}
	a.loadSettings(path)
	if a.warning != "" {
		return errors.New(msg("設定ファイルを確認してください。", "Check stream.json."))
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New(msg("対話端末が必要です。", "An interactive terminal is required."))
	}
	fmt.Print(msg("配信用ユーザーID: ", "Streaming ID: "))
	id, e := bufio.NewReader(os.Stdin).ReadString('\n')
	id = strings.TrimSpace(id)
	if e != nil || !userPattern.MatchString(id) {
		return errors.New("ID: [A-Za-z0-9._@-] (1-64)")
	}
	read := func(prompt string) (string, error) {
		fmt.Print(prompt)
		b, e := term.ReadPassword(fd)
		fmt.Println()
		defer clear(b)
		if e != nil || !validPassword("password", string(b)) {
			return "", errors.New(msg("空白なしの半角英数字・記号12〜128文字が必要です。", "Use 12–128 printable ASCII characters without spaces."))
		}
		return string(b), nil
	}
	password, e := read(msg("配信用パスワード: ", "Streaming password: "))
	if e != nil {
		return e
	}
	repeat, e := read(msg("再入力: ", "Confirm password: "))
	if e != nil {
		return e
	}
	s := a.saved
	s.AuthMode = "password"
	s.UserID = id
	if a.configure(s, password, repeat) != nil {
		return errors.New(msg("入力の一致と保存先を確認してください。", "Check matching passwords and directory permissions."))
	}
	fmt.Println(msg("保存しました。次回からパスワード併用です。", "Saved. Password authentication is enabled for the next launch."))
	return nil
}
func commandLine() bool {
	args := os.Args[1:]
	if cliOnly == "" && (len(args) == 0 || strings.HasPrefix(args[0], "-") && args[0] != "--help") {
		return false
	}
	if err := runCLI(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return true
}
func runCLI(args []string) error {
	if len(args) > 0 && args[0] == "update" {
		return updateCLI(args[1:])
	}
	if len(args) > 0 && args[0] == "profile" {
		return profileCLI(args[1:])
	}
	for _, s := range args {
		if strings.ContainsAny(s, " \t\r\n") {
			return errors.New(usage)
		}
	}
	line := strings.Join(args, " ")
	switch line {
	case "", "--help", "help":
		fmt.Println(usage)
		return nil
	case "config apply":
		return errors.New(msg("設定反映はアプリを再起動し、配信と共有を切断します。続行は config apply --yes", "This restarts the app and disconnects streaming and sharing. Use config apply --yes"))
	case "consent", "setup", "start", "start --share", "auth set", "config apply --yes", "stop", "share stop", "status":
	default:
		return errors.New(usage)
	}
	dir, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	path := filepath.Join(dir, configDir, "stream.json")
	switch line {
	case "consent":
		a := &app{path: path}
		a.initConsent()
		if err := a.consoleConsent(userTerminal()); err != nil {
			return err
		}
		fmt.Println(msg("現在の案内に同意済みです。", "Current notice accepted."))
		return nil
	case "setup", "start", "start --share":
		return consoleSession(path, line)
	case "auth set", "config apply --yes":
		if !consentSaved(path) {
			return errors.New(msg("先に consent を実行してください。", "Run consent first."))
		}
	}
	if line == "auth set" {
		return setupCredential(path)
	}
	file := controlFile(path)
	key, e := os.ReadFile(file)
	unavailable := errors.New(msg("同じユーザーのアプリに接続できません。起動状態を確認してください。", "Cannot reach the app for this user. Check its status."))
	if e != nil || len(key) != 64 {
		return unavailable
	}
	state, e := control(string(key), "status")
	if e != nil {
		return unavailable
	}
	if line == "status" {
		fmt.Println(state)
		return nil
	}
	op := "exit"
	if line == "share stop" {
		if state == "local" {
			fmt.Println("local")
			return nil
		}
		op = "stop"
	}
	var launch *exec.Cmd
	if line == "config apply --yes" {
		a := &app{}
		a.loadSettings(path)
		_, e = os.Stat(path)
		_, profileErr := newFleet(a, "", a.saved)
		if e != nil || profileErr != nil || a.warning != "" || !a.readyFor(a.saved) {
			return errors.New(msg("設定または認証情報が無効です。停止しません。", "Invalid settings or credentials. App not stopped."))
		}
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		if runtime.GOOS == "windows" {
			exe = filepath.Join(filepath.Dir(exe), "TailtomyBrowser.exe")
		}
		if _, e = os.Stat(exe); e != nil {
			return e
		}
		options, err := control(string(key), "options")
		if err != nil {
			return unavailable
		}
		flags := strings.Fields(options)
		for _, arg := range flags {
			if !restartOption.MatchString(arg) {
				return unavailable
			}
		}
		launch = exec.Command(exe, flags...)
		detach(launch)
	}
	if _, e = control(string(key), op); e != nil {
		return errors.New(msg("操作を受け付けられません。状態を確認してください。", "Command refused. Check status."))
	}
	for i := 0; i < 300; i++ {
		time.Sleep(100 * time.Millisecond)
		if op == "stop" {
			if s, e := control(string(key), "status"); e == nil && s == "local" {
				fmt.Println("local")
				return nil
			}
		} else if _, e := os.Stat(file); os.IsNotExist(e) {
			if launch == nil {
				fmt.Println("stopped")
				return nil
			}
			time.Sleep(500 * time.Millisecond)
			if e := launch.Start(); e != nil {
				return e
			}
			go launch.Wait()
			for j := 0; j < 100; j++ {
				time.Sleep(100 * time.Millisecond)
				if next, e := os.ReadFile(file); e == nil && len(next) == 64 && string(next) != string(key) {
					if s, e := control(string(next), "status"); e == nil {
						fmt.Println("restarted:", s)
						return nil
					}
				}
			}
			return unavailable
		}
	}
	return errors.New(msg("操作の完了を確認できません。", "Operation did not complete in time."))
}
