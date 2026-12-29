package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"golang.org/x/term"
)

// Read the same static paragraphs that the browser displays. Reject an
// unexpected template rather than asking for agreement to a partial notice.
func noticeText(translate func(string) string) (string, error) {
	var lines []string
	for _, line := range strings.Split(consentHTML, "\n") {
		line = strings.TrimSpace(line)
		for _, tag := range []string{"h1", "p"} {
			if text, ok := strings.CutPrefix(line, "<"+tag+">"); ok {
				text, ok = strings.CutSuffix(text, "</"+tag+">")
				if !ok || text == "" || strings.ContainsAny(text, "<&") || english[text] == "" {
					return "", errors.New("invalid consent message")
				}
				lines = append(lines, translate(text))
			}
		}
	}
	if len(lines) != 3 {
		return "", errors.New("invalid consent message")
	}
	return strings.Join(lines, "\n\n"), nil
}

type terminal struct {
	in          *bufio.Reader
	out         io.Writer
	interactive bool
}

func userTerminal() *terminal {
	return &terminal{bufio.NewReader(os.Stdin), os.Stdout, term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))}
}
func (t *terminal) confirm(prompt string) bool {
	if !t.interactive {
		return false
	}
	if _, err := fmt.Fprint(t.out, prompt, " [y/N] "); err != nil {
		return false
	}
	line, err := t.in.ReadString('\n')
	return err == nil && strings.EqualFold(strings.TrimSpace(line), "y")
}
func (a *app) consoleConsent(t *terminal) error {
	if !a.needsConsent() {
		return nil
	}
	if !t.interactive {
		return errors.New(msg("対話端末で consent を実行してください。", "Run consent in an interactive terminal."))
	}
	body, err := noticeText(nativeText)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintln(t.out, body); err != nil {
		return err
	}
	if !t.confirm(msg("上記の内容を確認し、同意しますか？", "Have you read and agreed to the above?")) {
		return errors.New(msg("同意を確認できないため終了します。", "Consent not given. Exiting."))
	}
	return a.acceptPolicy()
}

// Reuse the dashboard's diagnostic steps. Agreement to the notice never
// doubles as approval for an installation or a system change.
func (a *app) setupAction(r *pcReport) action {
	if a.terminal == nil {
		return <-a.actions
	}
	t := a.terminal
	fmt.Fprintln(t.out, nativeText(r.Title))
	guide := nativeText(r.Guide)
	if !nativeJapanese() {
		for _, part := range []string{"このPCの ", " に不足しているソフトを追加します。内容を確認してから進めてください。", " の VERSION が 2 であることを確認し、再診断してください。"} {
			guide = strings.ReplaceAll(guide, part, nativeText(part))
		}
	}
	if guide != "" {
		fmt.Fprintln(t.out, guide)
	}
	if r.Command != "" {
		fmt.Fprintln(t.out, r.Command)
	}
	op := r.Step
	prompt := msg("この変更を実行しますか？", "Proceed with this change?")
	switch {
	case r.Packages != "":
		fmt.Fprintln(t.out, nativeText(setupInfo))
		fmt.Fprintln(t.out, r.Packages)
		op = "install"
	case op == "software":
		prompt = msg("今回はソフトウェア描画で続行しますか？", "Use software rendering for this session?")
	case op == "installWSL" || op == "createUbuntu":
	default:
		return action{Op: "exit"}
	}
	if t.confirm(prompt) {
		return action{Op: op, Consent: true}
	}
	return action{Op: "exit"}
}

func consoleSession(path, command string) error {
	setupOnly := command == "setup"
	a := &app{path: path, terminal: userTerminal(), actions: make(chan action), done: make(chan struct{})}
	a.initConsent()
	if err := a.consoleConsent(a.terminal); err != nil {
		return err
	}
	configurePlatform()
	l, err := net.Listen("tcp4", host)
	if err != nil {
		return errors.New(msg("管理ポートが使用中です。先にアプリを終了してください。", "Management port in use. Stop the app first."))
	}
	defer l.Close()
	a.loadSettings(path)
	if !setupOnly && (a.warning != "" || !a.readyFor(a.saved)) {
		return errors.New(msg("stream.json と認証設定を確認してください。", "Check stream.json and credentials."))
	}
	user, ok := a.prepareHost()
	if !ok {
		return errors.New(msg("準備が完了していません。案内を確認して再実行してください。", "Setup incomplete. Review the instructions and run again."))
	}
	if setupOnly {
		fmt.Println(msg("配信の準備ができました。", "Ready to stream."))
		return nil
	}
	if command == "start --share" && !a.saved.AutoShare {
		fmt.Println(msg("このPCのTCP 18081に接続を許可した端末が配信を操作できます。証明書の発行でPCのTailscale名が公開ログに残ります。", "Devices allowed to reach TCP 18081 can control this stream. Certificate issuance records this PC’s Tailscale name publicly."))
		if !a.terminal.confirm(msg("今回だけTailscaleで共有しますか？", "Share this session over Tailscale?")) {
			return errors.New(msg("共有と配信を中止しました。", "Sharing and streaming cancelled."))
		}
		a.saved.AutoShare = true
	}
	if !a.saved.AutoShare && a.saved.AuthMode == "tailscale" {
		fmt.Println(msg("PC内のみで起動します。スマホからの接続には start --share を使ってください。", "Local only. For phone access, run start --share."))
	}
	defer a.enableControl()()
	if a.controlKey == "" {
		return errors.New(msg("操作用の鍵を保存できません。", "Cannot save the control key."))
	}
	// Console runs expose only the same authenticated loopback controls.
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.URL.Path != "/control" {
			http.NotFound(w, r)
			return
		}
		a.controlRequest(w, r)
	}), ReadHeaderTimeout: 5 * time.Second}
	go server.Serve(l)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()
	defer close(a.done)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt)
	defer signal.Stop(signals)
	go func() {
		select {
		case <-signals:
			select {
			case a.actions <- action{Op: "exit"}:
			case <-a.done:
			}
		case <-a.done:
		}
	}()
	fmt.Println(msg("配信を開始します。終了は Ctrl+C または別の端末で stop を実行してください。", "Starting stream. Press Ctrl+C or run stop in another terminal to quit."))
	a.start(user, a.snapshot())
	if a.current().State != "closing" {
		return errors.New(msg("配信を終了しました。", "Stream ended."))
	}
	return nil
}
