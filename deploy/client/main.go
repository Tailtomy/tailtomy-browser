package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	qrcode "github.com/skip2/go-qrcode"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed dashboard.html
var dashboardTemplate string

//go:embed play/tailtomy.svg
var logoSVG []byte

// Management pages also work before setup, with no external asset requests.
func withLogo(page string) string {
	page = strings.Replace(page, "</style>", languageCSS+"</style>", 1)
	return strings.ReplaceAll(page, "{{logo}}", "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString(logoSVG))
}

var html = withLogo(dashboardTemplate)

//go:embed dashboard.js
var js string

//go:embed watch.py
var capture string

//go:embed trial.html
var trial string

// Set before the gateway is opened, then immutable for this process.
var online bool

func setSessionOnline(value bool) { online = value }
func navigationEnabled() bool     { return online }

const host = "127.0.0.1:18769"
const origin = "http://" + host
const local = "http://127.0.0.1:18768"

type view struct{ State, Message, URL, QR string }
type action struct {
	Op, Password string
	Consent      bool
}
type app struct {
	fleet      *screenFleet
	instance   *screenRun
	backendID  string
	backendURL string

	terminal    *terminal
	controlKey  string
	credentials *credential
	configuring sync.Mutex
	player      *player
	displayKey  string
	sync.Mutex
	ts            tsSetup
	pc            *pcReport
	v             view
	key           string
	accepted      chan struct{}
	actions       chan action
	done          chan struct{}
	saved         settings
	active        *settings
	path, warning string
}

func (a *app) show(v view) {
	a.Lock()
	a.v = v
	a.Unlock()
	if a.terminal != nil {
		fmt.Fprintln(a.terminal.out, v.State, nativeText(v.Message))
		if v.State == "shared" && a.terminal.interactive {
			fmt.Fprintln(a.terminal.out, v.URL+"play/")
		}
	}
}
func (a *app) current() view                    { a.Lock(); defer a.Unlock(); return a.v }
func cmd(path string, args ...string) *exec.Cmd { c := exec.Command(path, args...); hide(c); return c }
func output(c *exec.Cmd) (string, error) {
	b, err := c.Output()
	return strings.TrimSpace(string(b)), err
}
func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'unsafe-inline'; img-src data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	// The private Linux launcher is a file: URL. Only the public panel shell
	// may be reached via a cross-site top-level navigation. APIs still require the panel key.
	launcherNavigation := r.Method == "GET" && r.URL.Path == "/" && r.Header.Get("Sec-Fetch-Mode") == "navigate"
	if r.Host != host || (r.Header.Get("Sec-Fetch-Site") == "cross-site" && !launcherNavigation) {
		w.WriteHeader(403)
		return
	}
	if r.URL.Path == "/control" {
		a.controlRequest(w, r)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if a.needsConsent() {
			io.WriteString(w, consentHTML)
		} else {
			io.WriteString(w, html)
		}
		return
	}
	if r.Method == "GET" && r.URL.Path == "/consent.js" {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, localeScript+`const policyVersion = "`+policyVersion+`";`+consentJS)
		return
	}
	if a.needsConsent() || r.URL.Path == "/consent" {
		if r.Method != "POST" || r.URL.Path != "/consent" || r.Header.Get("Origin") != origin || r.Header.Get("Content-Type") != "application/json" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Panel")), []byte(a.key)) != 1 {
			w.WriteHeader(403)
			return
		}
		if !a.needsConsent() {
			w.WriteHeader(409)
			return
		}
		a.consentRequest(w, r)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/tailscale-guide" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Query().Get("lang") == "en" {
			io.WriteString(w, englishGuide)
		} else {
			io.WriteString(w, guide)
		}
		return
	}
	if r.Method == "GET" && r.URL.Path == "/dashboard.js" {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, localeScript+`const appVersion = "`+currentVersion+`";`+js)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Panel")), []byte(a.key)) != 1 {
		w.WriteHeader(403)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/diagnostics" {
		diagnostics(w, r, a.current().State == "shared")
		return
	}
	if r.Method == "GET" && r.URL.Path == "/status" {
		w.Header().Set("Content-Type", "application/json")
		a.displayCookie(w, r)
		json.NewEncoder(w).Encode(a.status())
		return
	}
	if r.URL.Path == "/profiles" {
		a.Lock()
		f := a.fleet
		a.Unlock()
		if f == nil || a.key == "" || (a.current().State != "local" && a.current().State != "shared" && a.current().State != "waiting") {
			w.WriteHeader(409)
			return
		}
		f.admin(w, r)
		return
	}
	if r.Method != "POST" || (r.URL.Path != "/action" && r.URL.Path != "/settings" && r.URL.Path != "/configure" && r.URL.Path != "/update/check" && r.URL.Path != "/update/apply") || r.Header.Get("Origin") != origin || r.Header.Get("Content-Type") != "application/json" {
		w.WriteHeader(403)
		return
	}
	if r.URL.Path == "/update/check" || r.URL.Path == "/update/apply" {
		a.updateRequest(w, r, r.URL.Path == "/update/apply")
		return
	}
	if r.URL.Path == "/configure" {
		var body struct {
			Settings         settings
			Password, Repeat string
			EndSession       bool
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768))
		d.DisallowUnknownFields()
		if d.Decode(&body) != nil || d.Decode(new(any)) != io.EOF {
			w.WriteHeader(400)
			return
		}
		a.configuring.Lock()
		defer a.configuring.Unlock()
		active := a.status().Active
		stop := active != nil && (body.Password != "" || active.AuthMode != body.Settings.AuthMode || active.UserID != body.Settings.UserID)
		if stop && !body.EndSession {
			w.WriteHeader(409)
			return
		}
		if a.configure(body.Settings, body.Password, body.Repeat) != nil {
			w.WriteHeader(400)
			return
		}
		if stop {
			select {
			case a.actions <- action{Op: "exit"}:
				w.WriteHeader(202)
			case <-time.After(3 * time.Second):
				w.WriteHeader(409)
			}
			return
		}
		w.WriteHeader(204)
		return
	}
	if r.URL.Path == "/settings" {
		s, err := decodeSettings(http.MaxBytesReader(w, r.Body, 32768))
		if err != nil {
			w.WriteHeader(400)
			return
		}
		if active := a.status().Active; active != nil && (active.AuthMode != s.AuthMode || active.UserID != s.UserID) {
			w.WriteHeader(409)
			return
		}
		if !a.readyFor(s) {
			w.WriteHeader(400)
			return
		}
		if a.saveSettings(s) != nil {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(204)
		return
	}
	var x action
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&x) != nil {
		w.WriteHeader(400)
		return
	}
	if x.Op == "installTS" {
		a.installRequest(w, x)
		return
	}
	if (x.Op == "installWSL" || x.Op == "createUbuntu") && (!x.Consent || a.current().State != "preflight") {
		w.WriteHeader(409)
		return
	}
	if x.Op == "start" && (x.Password != "" || !a.readyFor(a.status().Saved)) {
		w.WriteHeader(400)
		return
	}
	if (x.Op == "share" || x.Op == "install" || x.Op == "start") && !x.Consent {
		w.WriteHeader(400)
		return
	}
	select {
	case a.actions <- x:
		w.WriteHeader(202)
	case <-time.After(2 * time.Second):
		w.WriteHeader(409)
	}
}

func validPassword(mode, password string) bool {
	if mode == "tailscale" {
		return password == ""
	}
	return len(password) >= 12 && len(password) <= 128 && regexp.MustCompile("^[!-~]+$").MatchString(password)
}

type route struct {
	TCP map[string]struct{ HTTPS bool }
	Web map[string]struct {
		Handlers map[string]struct{ Proxy string }
	}
}
type config struct {
	route
	Foreground map[string]route
}

func endpoint(data []byte) string                   { return endpointFor(data, local) }
func endpointFor(data []byte, target string) string { return routeURL(data, target, "18081") }
func routeURL(data []byte, target, port string) string {
	var c config
	if json.Unmarshal(data, &c) != nil {
		return ""
	}
	routes := []route{c.route}
	for _, r := range c.Foreground {
		routes = append(routes, r)
	}
	for _, r := range routes {
		if !r.TCP[port].HTTPS {
			continue
		}
		for h, e := range r.Web {
			if len(h) < 260 && regexp.MustCompile(`^[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)+\.ts\.net:`+port+"$").MatchString(h) && strings.TrimSuffix(e.Handlers["/"].Proxy, "/") == target {
				return "https://" + h + "/"
			}
		}
	}
	return ""
}
func available() bool {
	v, err := output(cmd(tsPath(), "serve", "status"))
	if err != nil {
		return false
	}
	if v == "No serve config" {
		return true
	}
	v, err = output(cmd(tsPath(), "serve", "status", "--json"))
	var c map[string]any
	return err == nil && json.Unmarshal([]byte(v), &c) == nil && c != nil && len(c) == 0
}
func qr(url string) string {
	png, err := qrcode.Encode(url, qrcode.Medium, 420)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}

func (a *app) run() {
	defer close(a.done)
	for a.needsConsent() {
		select {
		case <-a.accepted:
		case <-time.After(time.Second):
			a.refreshConsent()
		case x := <-a.actions:
			if x.Op == "exit" {
				return
			}
		}
	}
	user, ok := a.prepareHost()
	if !ok {
		return
	}
	if cfg, automatic := a.sessionSettings(true); automatic {
		a.start(user, cfg)
		return
	}
	a.show(view{State: "setup"})
	for {
		x := <-a.actions
		if x.Op == "exit" {
			return
		}
		if x.Op == "recheckPC" {
			user, ok = a.prepareHost()
			if !ok {
				return
			}
			a.show(view{State: "setup"})
			continue
		}
		if x.Op == "start" && x.Consent {
			cfg := a.snapshot()
			if !a.readyFor(cfg) {
				a.fail("認証設定が変更されました。アプリを開き直してください。")
				return
			}

			a.start(user, cfg)
			return
		}
	}
}
func (a *app) waitExit() {
	for x := range a.actions {
		if x.Op == "exit" {
			return
		}
	}
}
func (a *app) fail(s string) {
	a.show(view{State: "error", Message: s})
	if a.terminal == nil && a.instance == nil {
		a.waitExit()
	}
}
func (a *app) start(user string, cfg settings) {
	setSessionOnline(cfg.Online)
	if cfg.AuthMode == "password" {
		cred, err := readCredential(a.path, cfg.UserID)
		if err != nil {
			a.fail("配信用パスワードを設定してください。")
			return
		}
		a.credentials = cred
	}
	if !a.prepareAudio(cfg) {
		return
	}
	f, err := newFleet(a, user, cfg)
	if err != nil {
		a.fail("プロファイルの設定を読み込めません。")
		return
	}
	a.Lock()
	a.fleet = f
	a.Unlock()
	defer f.close()
	a.show(view{State: "busy", Message: "配信を準備しています。"})
	f.autoStart()
	closeGateway, e := a.openGateway("")
	if e != nil {
		a.fail("接続用の18770番を使用できません。アプリを終了して再度お試しください。")
		return
	}
	defer closeGateway()
	a.show(view{State: "local"})
	var serve *exec.Cmd
	var ended chan struct{}
	stop := func() {
		if serve != nil {
			serve.Process.Kill()
			<-ended
			serve = nil
			ended = nil
		}
	}
	defer stop()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	var since time.Time
	beginShare := func() {
		if dedicatedSocket() != "" || serve != nil {
			return
		}
		a.show(view{State: "waiting"})
		if !available() {
			a.show(view{State: "local", Message: "Tailscale Serve の状態を取得できないか、既存の共有設定があります。自動診断を確認してください。"})
			return
		}
		c := cmd(tsPath(), "serve", "--https=18081", cfg.target())
		if c.Start() != nil {
			a.show(view{State: "local", Message: "Tailscaleを起動できません。"})
			return
		}
		serve = c
		ended = make(chan struct{})
		since = time.Now()
		go func(done chan struct{}) { c.Wait(); close(done) }(ended)
	}
	// Only once per stream. Explicit stop or loss of Serve never re-enables it.
	if cfg.AutoShare && dedicatedSocket() == "" {
		if readyToShare(sharingChecks(context.Background(), false)) {
			beginShare()
		} else {
			a.show(view{State: "local", Message: "自動共有を開始できません。Tailscale の診断を確認し、手動で共有してください。"})
		}
	}
	for {
		select {
		case <-ended:
			stop()
			a.show(view{State: "local", Message: "共有が終了しました。Tailscale の接続状態と HTTPS の診断結果を確認してください。"})
		case x := <-a.actions:
			switch x.Op {
			case "exit":
				a.show(view{State: "closing"})
				return
			case "stop":
				stop()
				a.show(view{State: "local"})
			case "share":
				if x.Consent {
					beginShare()
				}
			}
		case <-ticker.C:
			if serve == nil {
				continue
			}
			b, e := cmd(tsPath(), "serve", "status", "--json").Output()
			url := endpointFor(b, cfg.target())
			if e != nil || url == "" {
				a.show(view{State: "waiting"})
				if time.Since(since) > 30*time.Second {
					stop()
					a.show(view{State: "local", Message: "接続先を確認できず共有を中止しました。TailscaleのHTTPS設定を確認してください。"})
				}
				continue
			}
			since = time.Now()
			if a.current().URL != url {
				a.show(view{State: "shared", URL: url, QR: qr(url + "play/")})
			}
		}
	}
}
func main() {
	if updateChild() || commandLine() {
		return
	}
	configurePlatform()
	defer cleanupLauncher()
	html = strings.NewReplacer("{{phoneQR}}", qr("https://tailscale.com/download"), "{{platform}}", platformName, "{{startInfo}}", startInfo, "{{setupInfo}}", setupInfo).Replace(html)
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return
	}
	a := &app{key: hex.EncodeToString(key[:]), actions: make(chan action), done: make(chan struct{}), v: view{State: "busy", Message: "実行環境を確認しています。"}}
	if reopen(origin + "/#" + a.key) {
		return
	}
	l, err := net.Listen("tcp", host)
	if err != nil {
		alert("管理画面用の 127.0.0.1:18769 を使用できません。既に起動中の画面がないか確認してください。")
		return
	}
	path := ""
	if dir, e := os.UserConfigDir(); e == nil {
		path = filepath.Join(dir, configDir, "stream.json")
	}
	a.loadSettings(path)
	if path != "" {
		defer a.enableControl()()
	}
	a.initConsent()
	if a.needsConsent() && platformName == "LINUX" {
		fmt.Println(msg("画面がない場合は別の端末で ./tailtomy-browser consent を実行してください。", "Without a display, run ./tailtomy-browser consent in another terminal."))
	}
	s := http.Server{Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	go s.Serve(l)
	if !launchDashboard(origin+"/#"+a.key, a.needsConsent() || a.status().Saved.OpenDashboard) {
		alert("既定のブラウザを開けませんでした。")
		return
	}
	a.watchExit()
	go a.run()
	<-a.done
	time.Sleep(500 * time.Millisecond)
	s.Close()
}

func (a *app) runScreen(user string, cfg settings) {
	password, e := randomSecret()
	if e != nil {
		a.fail("配信用の一時認証を準備できません。")
		return
	}

	p, err := openPlayer(filepath.Dir(a.path))
	if err != nil {
		a.fail("プレイヤーの保存先を開けません。空き容量と書き込み権限を確認してください。")
		return
	}
	defer p.close()
	p.screen = a.instance.id
	p.offline = !cfg.Online
	if err := a.instance.fleet.usePushKey(p); err != nil {
		a.fail("通知設定を読み込めません。")
		return
	}

	l, err := p.load()
	if err != nil {
		a.fail("保存データの形式を確認してください。")
		return
	}
	activeProfile := l.effective()
	if cfg.StartURL == "template" {
		cfg.StartURL = activeProfile.StartURL
	}
	worker, cleanup, err := a.launch(user, cfg)
	if err != nil {
		a.fail(err.Error())
		return
	}
	if worker == nil {
		return
	}
	defer cleanup()
	input, e := worker.StdinPipe()
	if e != nil {
		a.fail("配信の入力を準備できません。")
		return
	}
	out, e := worker.StdoutPipe()
	if e != nil {
		input.Close()
		a.fail("配信の状態を取得できません。")
		return
	}
	if worker.Start() != nil {
		input.Close()
		out.Close()
		a.fail("配信プロセスを起動できませんでした。")
		return
	}
	reader := newReader()
	samples := make(chan []byte, 2)
	ready := make(chan struct{}, 1)
	finished := make(chan struct{})
	var startupStage string
	go func() {
		scan := bufio.NewScanner(out)
		scan.Buffer(make([]byte, 65536), 2<<20)
		for scan.Scan() {
			if strings.HasPrefix(scan.Text(), "BOOT ") {
				startupStage = strings.TrimPrefix(scan.Text(), "BOOT ")
			} else if scan.Text() == "READY" {
				ready <- struct{}{}
			} else if bytes.HasPrefix(scan.Bytes(), []byte("TAB ")) {
				reader.receive(scan.Text())
			} else if b := scan.Bytes(); len(b) > 0 && b[0] == 123 {
				select {
				case samples <- append([]byte(nil), b...):
				default:
				}
			}
		}
		worker.Wait()
		close(finished)
	}()
	defer func() {
		input.Close()
		select {
		case <-finished:
		case <-time.After(16 * time.Second):
			worker.Process.Kill()
		}
	}()
	workerSettings := cfg
	workerSettings.AuthMode = "tailscale"
	workerSettings.UserID = "rbr"
	workerSettings.StartURL = "" // Only send the URL once, through the tab command.
	err = json.NewEncoder(input).Encode(map[string]any{"waitForReader": cfg.Online && cfg.StartURL != "", "readerID": strings.TrimSpace(readerID), "trial": trial, "watch": capture, "interval": activeProfile.Interval, "region": activeProfile.Region, "password": workerSecret(password), "settings": workerSettings})
	if err != nil {
		input.Close()
		a.fail("配信の初期設定に失敗しました。")
		return
	}
	select {
	case <-ready:
	case <-finished:
		a.fail(startupFailure(startupStage))
		return
	case <-time.After(60 * time.Second):
		input.Close()
		a.fail("仮想画面の起動がタイムアウトしました。")
		return
	}
	for i := 0; i < 10 && !a.protected(); i++ {
		time.Sleep(400 * time.Millisecond)
	}
	if !a.protected() {
		input.Close()
		a.fail("配信サーバーの応答を確認できません。")
		return
	}
	{
		p.width, p.height = cfg.Width, cfg.Height
		p.fixedResolution = cfg.FixedResolution
		a.player = p
		sendTab := func(key, target string) func(string) error {
			return func(id string) error {
				command := map[string]string{"id": id}
				if target != "" {
					command[key] = target
				}
				return json.NewEncoder(input).Encode(command)
			}
		}
		p.location = func(ctx context.Context) (string, error) {
			return reader.read(ctx, false, sendTab("location", "display"), displayAddress.MatchString)
		}
		p.currentURL = func(ctx context.Context) (string, error) {
			return reader.current(ctx, sendTab("", ""))
		}
		p.navigate = func(ctx context.Context, raw string) error {
			if !cfg.Online || !webAddress(raw) {
				return os.ErrInvalid
			}
			_, err := reader.exchange(ctx, true, sendTab("open", raw))
			return err
		}
		p.history = func(ctx context.Context, direction string) error {
			if direction != "back" && direction != "forward" && direction != "reload" && direction != "scrollLeft" && direction != "scrollRight" {
				return os.ErrInvalid
			}
			_, err := reader.exchange(ctx, true, sendTab("history", direction))
			return err
		}
		// Navigate once before exposing the player. Reconnecting must never reset a tab.
		if cfg.StartURL != "" && cfg.Online {
			if err := p.navigate(context.Background(), cfg.StartURL); err != nil {
				a.Lock()
				a.warning = "起動ページを開けませんでした。専用拡張の有効化を確認してください。"
				a.Unlock()
			}
		}
		p.setCapture(activeProfile)
		p.captureConfig = func(interval int, area region) error {
			return json.NewEncoder(input).Encode(map[string]any{"interval": interval, "region": area})
		}
		go p.schedule()
		go p.collect(samples)

		a.instance.publish(a, p, password)
		defer a.instance.withdraw()
		tick := time.NewTicker(3 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-finished:
				a.fail("配信が終了しました。")
				return
			case <-a.instance.stop:
				return
			case <-tick.C:
				if !a.protected() {
					a.fail("配信の認証を確認できません。")
					return
				}
			}
		}
	}
}
