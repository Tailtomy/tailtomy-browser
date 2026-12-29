package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"time"
)

//go:embed tailscale-guide.html
var guide string

type check struct {
	LinuxStep     string `json:",omitempty"`
	Command       string `json:",omitempty"`
	NeedsHTTPS    bool   `json:",omitempty"`
	Missing       bool   `json:",omitempty"`
	Label, Detail string
	OK            bool
}

func diagnostics(w http.ResponseWriter, r *http.Request, shared bool) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sharingChecks(r.Context(), shared))
}
func sharingChecks(parent context.Context, shared bool) []check {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	socket := dedicatedSocket()
	run := func(args ...string) ([]byte, error) {
		if socket != "" {
			args = append([]string{"--socket=" + socket}, args...)
		}
		c := exec.CommandContext(ctx, tsPath(), args...)
		hide(c)
		return c.Output()
	}
	rows := inspectTS(run, socket != "", shared)
	if platformName == "LINUX" && socket == "" && !shared {
		rows = linuxSharing(rows, run)
	}
	return rows
}

// A phone may be asleep when the host starts.
func readyToShare(rows []check) bool {
	ready := false
	for _, row := range rows {
		if row.Label != "スマホ" && !row.OK {
			return false
		}
		if row.Label == "Serve" {
			ready = true
		}
	}
	return ready
}

// Only fixed messages leave the panel API. Never return CLI output or peer identities.
func inspectTS(run func(...string) ([]byte, error), dedicated, shared bool) []check {
	var rows []check
	add := func(label string, ok bool, detail string) {
		rows = append(rows, check{Label: label, Detail: detail, OK: ok})
	}
	b, err := run("status", "--json")
	var st struct {
		BackendState   string
		CurrentTailnet struct{ MagicDNSEnabled *bool }
		CertDomains    []string
		Peer           map[string]struct {
			OS     string
			Online bool
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		add("PC", false, "標準の場所にTailscaleが見つかりません。ガイドから導入してください。")
		rows[0].Missing = true
		return rows
	}
	if err != nil || json.Unmarshal(b, &st) != nil {
		add("PC", false, "状態を取得できません。Tailscaleの起動と利用権限を確認してください。")
		return rows
	}
	if st.BackendState != "Running" {
		msg := map[string]string{"NeedsLogin": "PCでTailscaleにログインしてください。", "NeedsMachineAuth": "管理者に端末の承認を依頼してください。", "Stopped": "PCでTailscaleを接続してください。"}[st.BackendState]
		if msg == "" {
			msg = "接続を確認できません。少し待って再診断してください。"
		}
		add("PC", false, msg)
		if platformName == "LINUX" && st.BackendState == "NeedsLogin" {
			rows[0].LinuxStep = "login"
			rows[0].Command = "sudo tailscale up"
		}
		return rows
	}
	add("PC", true, "Tailscaleに接続中")
	phone := false
	for _, p := range st.Peer {
		if p.Online && (strings.EqualFold(p.OS, "ios") || strings.EqualFold(p.OS, "android")) {
			phone = true
			break
		}
	}
	if phone {
		add("スマホ", true, "オンラインのモバイル端末あり")
	} else {
		add("スマホ", false, "オンラインの端末を確認できません。スマホの接続と参加先を確認してください。")
	}
	if m := st.CurrentTailnet.MagicDNSEnabled; m == nil || !*m {
		add("MagicDNS", false, "管理者にMagicDNSの設定を確認してください。")
	} else {
		add("MagicDNS", true, "有効")
	}
	if len(st.CertDomains) == 0 {
		add("HTTPS", false, "証明書の対象名を確認できません。新規ネットワークでは HTTPS Certificates を確認してください。")
		rows[len(rows)-1].NeedsHTTPS = true
	} else {
		add("HTTPS", true, "証明書の対象名あり")
	}
	b, err = run("serve", "status", "--json")
	var raw map[string]any
	if err != nil || json.Unmarshal(b, &raw) != nil || raw == nil {
		add("Serve", false, "共有設定を取得できません。Tailscaleのバージョンと権限を確認してください。")
	} else if dedicated {
		add("専用経路", routeURL(b, "http://127.0.0.1:18771", "443") != "", "専用ノードのHTTPS 443 → 配信中継")
	} else if shared && endpointFor(b, gateway) != "" {
		add("Serve", true, "HTTPS 18081で共有中")
	} else if len(raw) == 0 && !shared {
		add("Serve", true, "既存設定なし · 共有時にTCP 18081を使用")
	} else {
		add("Serve", false, "共有設定が想定と異なります。既存の共有を上書きせず、管理者に確認してください。")
	}
	return rows
}

// Reading Serve status alone does not establish that the current account can start it.
// Never expose names, full preferences, or credentials to the dashboard.
func linuxSharing(rows []check, run func(...string) ([]byte, error)) []check {
	if len(rows) == 0 {
		return rows
	}
	if rows[0].Missing {
		rows[0].LinuxStep = "install"
		rows[0].Detail = "スマホ共有は任意です。展開先の端末で Tailscale を導入し、再診断してください。"
		rows[0].Command = "bash ./setup-ubuntu.sh tailscale"
		return rows
	}
	if !rows[0].OK {
		return rows
	}
	b, e := run("debug", "prefs")
	// OperatorUser uses omitempty when no operator has been assigned.
	var prefs struct {
		OperatorUser string
		WantRunning  *bool
	}
	u, err := user.Current()
	name := ""
	if err == nil {
		name = u.Username
	}
	if e != nil || err != nil || name == "" || json.Unmarshal(b, &prefs) != nil || prefs.WantRunning == nil {
		return append(rows, check{Label: "Serve 操作権限", Detail: "権限を確認できません。共有前に管理者へ確認してください。"})
	}
	if prefs.OperatorUser == name {
		return append(rows, check{Label: "Serve 操作権限", Detail: "実行ユーザーが operator です。", OK: true})
	}
	c := check{Label: "Serve 操作権限", LinuxStep: "operator", Detail: "別の operator が設定済みです。上書きせず、管理者に相談してください。"}
	if prefs.OperatorUser == "" {
		c.Detail = "アプリを起動した本人の端末で実行します。この PC の Tailscale 設定全般を操作できる権限です。許可する場合だけ実行し、再診断してください。"
		c.Command = `sudo tailscale set --operator="$(id -un)"`
	}
	return append(rows, c)
}
