package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type linuxFacts struct {
	ubuntu, root, port, software bool
	cli, helper, maps, ids       bool
	session, service, rootful    bool
	reachable, rootless, image   bool
	gpu                          string
	ram, free                    uint64
}

func subordinate(data, name, uid string) bool {
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Split(strings.TrimSpace(line), ":")
		if len(fields) != 3 || (fields[0] != uid && (name == "" || fields[0] != name)) {
			continue
		}
		_, err := strconv.ParseUint(fields[1], 10, 32)
		count, e := strconv.ParseUint(fields[2], 10, 32)
		if err == nil && e == nil && count >= 65536 {
			return true
		}
	}
	return false
}

func inspectLinux() linuxFacts {
	exists := func(p string) bool { _, e := os.Stat(p); return e == nil }
	read := func(p string) string { b, _ := os.ReadFile(p); return string(b) }
	release := strings.ReplaceAll("\n"+read("/etc/os-release")+"\n", "\"", "")
	uid := strconv.Itoa(os.Getuid())
	name := ""
	if u, e := user.Current(); e == nil {
		name = u.Username
	}
	hasRange := func(p string) bool { return subordinate(read(p), name, uid) }
	f := linuxFacts{
		ubuntu: runtime.GOARCH == "amd64" && strings.Contains(release, "\nID=ubuntu\n") && strings.Contains(release, "\nVERSION_ID=24.04\n"),
		root:   os.Getuid() == 0, cli: exists("/usr/bin/docker"), helper: exists("/usr/bin/dockerd-rootless-setuptool.sh"),
		maps: exists("/usr/bin/newuidmap") && exists("/usr/bin/newgidmap"), ids: hasRange("/etc/subuid") && hasRange("/etc/subgid"),
		session: exists("/run/user/" + uid + "/bus"), rootful: syscall.Access("/var/run/docker.sock", 2) == nil, software: *software,
	}
	home, _ := os.UserHomeDir()
	f.service = exists(filepath.Join(home, ".config/systemd/user/docker.service")) || exists("/usr/lib/systemd/user/docker.service")
	var info syscall.Sysinfo_t
	if syscall.Sysinfo(&info) == nil {
		f.ram = info.Totalram * uint64(info.Unit)
	}
	var disk syscall.Statfs_t
	if syscall.Statfs(home, &disk) == nil {
		f.free = disk.Bavail * uint64(disk.Bsize)
	}
	if l, e := net.Listen("tcp4", "127.0.0.1:18770"); e == nil {
		f.port = true
		l.Close()
	}
	if !f.software {
		path, e := chooseGPU(*gpuPath, 0)
		if e != nil {
			f.gpu = "blocked"
		} else if path != "" {
			f.gpu = "available"
		}
	}
	if !f.root && f.cli && exists(strings.TrimPrefix(dockerSocket(), "unix://")) {
		flags, e := dockerOutput(4*time.Second, "info", "--format", "{{json .SecurityOptions}}")
		var options []string
		f.reachable = e == nil && json.Unmarshal([]byte(flags), &options) == nil
		for _, opt := range options {
			if opt == "name=rootless" || strings.HasPrefix(opt, "name=rootless,") {
				f.rootless = f.reachable
			}
		}
		if f.rootless {
			_, e = dockerOutput(5*time.Second, "image", "inspect", image, "--format", "{{.Id}}")
			f.image = e == nil
		}
	}
	return f
}

func (f linuxFacts) report() *pcReport {
	r := &pcReport{}
	check := func(label string, ok bool, yes, no string) {
		if !ok {
			yes = no
		}
		r.Checks = append(r.Checks, pcCheck{label, yes, ok})
	}
	check("OS", f.ubuntu, "Ubuntu 24.04 x86-64", "検証対象は Ubuntu 24.04 x86-64 です。")
	check("実行ユーザー", !f.root, "一般ユーザー", "sudo で起動しないでください。")
	for _, v := range []struct {
		label string
		size  uint64
	}{{"メモリ", f.ram}, {"空き容量", f.free}} {
		check(v.label, v.size > 0, fmt.Sprintf("%.1f GiB", float64(v.size)/(1<<30)), "未確認")
	}
	check("Docker CLI", f.cli, "検出済み", "/usr/bin/docker がありません。")
	check("Rootless Docker", f.rootless, "接続済み", "ユーザー用 Docker に接続できません。")
	if !f.rootless {
		check("Rootless tools", f.helper, "検出済み", "セットアップツールがありません。")
		check("uidmap", f.maps, "検出済み", "newuidmap / newgidmap が必要です。")
		check("subuid / subgid", f.ids, "各 65,536 以上", "利用者への割り当てを確認してください。")
		check("systemd", f.session, "ユーザーセッションあり", "通常のログインセッションが必要です。")
	}
	if f.rootless {
		check("Chromium", f.image, "固定版を取得済み", "固定版の取得が必要です。")
	}
	check("PC内通信", f.port, "TCP 18770 OK", "TCP 18770 を使用できません。")
	switch {
	case f.software:
		check("GPU", true, "ソフトウェア描画を選択中", "")
	case f.gpu == "available":
		check("GPU", true, "描画デバイスにアクセス可能。実描画は起動後に確認します。", "")
	case !f.software && f.gpu == "blocked":
		check("GPU", false, "", "描画デバイスへのアクセスを確認できません。")
	default:
		check("GPU", false, "", "描画デバイスなし。ソフトウェア描画で続行します。")
	}
	next := func(title, guide, command string) { r.Title, r.Guide, r.Command = title, guide, command }
	switch {
	case f.root:
		next("一般ユーザーで起動してください", "アプリを終了し、sudo を付けずに起動してください。", "./tailtomy-browser")
	case !f.port:
		next("配信ポートを確認してください", "旧版が起動中なら終了してください。他のサービスは自動停止しません。", "ss -ltn 'sport = :18770'")
	case f.reachable && !f.rootless:
		next("Docker の接続先を確認してください", "ユーザー用ソケットの接続先が rootless ではありません。管理者に確認してください。", "")
	case !f.rootless && (!f.cli || !f.helper):
		if f.ubuntu && !f.cli && !f.helper {
			next("Docker を準備しましょう", "新規の Ubuntu では展開先で端末を開き、下のコマンドを実行してください。追加するパッケージを確認してから許可し、完了後に再診断します。", "bash ./setup-ubuntu.sh docker")
		} else {
			next("Rootless Docker の準備が必要です", "既存の Docker は削除せず、公式手順で Docker CLI と docker-ce-rootless-extras を確認してください。", "")
		}
	case !f.rootless && !f.maps:
		next("uidmap を追加してください", "端末で実行し、完了後に再診断してください。", "sudo apt install uidmap")
	case !f.rootless && !f.ids:
		next("ユーザー ID の割り当てを確認してください", "管理者に /etc/subuid と /etc/subgid の重複しない範囲を各 65,536 以上依頼してください。", "")
	case !f.rootless && !f.session:
		next("Ubuntu にログインし直してください", "ユーザーセッションを確認できません。通常の端末からアプリを再起動してください。", "")
	case !f.rootless && f.service:
		next("ユーザー用 Docker を起動してください", "起動後に再診断してください。失敗した場合は systemctl --user status docker で状態を確認します。", "systemctl --user start docker")
	case !f.rootless && f.rootful:
		next("既存の Docker を確認してください", "システム用 Docker に接続可能です。既存サービスは停止せず、管理者と公式の併用手順を確認してください。", "")
	case !f.rootless:
		next("ユーザー用 Docker を設定してください", "sudo を付けずに実行します。ユーザー用サービスが作成され、Docker の既定の接続先が変わります。", "dockerd-rootless-setuptool.sh install")
	case !f.software && f.gpu == "blocked":
		next("GPU が使用できません", "端末で権限を確認するか、この起動中のみソフトウェア描画を選択してください。", "ls -l /dev/dri/")
		r.Step = "software"
	case !f.image:
		next("専用ブラウザの準備", "固定版の配信用イメージを取得します。既存のブラウザ設定は引き継ぎません。", "")
		r.Packages = "LinuxServer Chromium"
	}
	return r
}

func (a *app) prepareHost() (string, bool) {
	return a.setupLinux(inspectLinux, func() error { _, e := dockerOutput(15*time.Minute, "pull", image); return e })
}
func (a *app) setupLinux(inspect func() linuxFacts, pull func() error) (string, bool) {
	failed := false
	for {
		a.show(view{State: "busy", Message: "Linux の配信環境を確認しています。"})
		r := inspect().report()
		if failed && r.Packages != "" {
			r.Title = "イメージを取得できません。通信と空き容量を確認してください。"
		}
		a.Lock()
		a.pc = r
		a.Unlock()
		if r.Title == "" {
			return "", true
		}
		a.show(view{State: "preflight"})
		for {
			x := a.setupAction(r)
			if x.Op == "exit" {
				return "", false
			}
			if x.Op == "recheckPC" {
				break
			}
			if x.Consent && x.Op == "software" && r.Step == "software" {
				*software = true
				break
			}
			if x.Consent && x.Op == "install" && r.Packages != "" {
				a.show(view{State: "busy", Message: "専用ブラウザのイメージを取得しています。"})
				failed = pull() != nil
				break
			}
		}
	}
}
