package main

import (
	"flag"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const configDir = "remote-browser-linux-trial"
const platformName = "LINUX"

const startInfo = "専用のrootless Dockerで配信を開始します。"
const setupInfo = "一般ユーザーのDockerに配信用イメージを取得します。OSの設定や既存コンテナは変更しません。"

var headless = flag.Bool("headless", false, nativeText("ブラウザを自動で開かず、本人専用の管理用HTMLを作る"))
var software = flag.Bool("software", false, nativeText("GPUなしで起動する"))
var gpuPath = flag.String("gpu", "auto", nativeText("auto または /dev/dri/renderD番号"))
var launcher string

func configurePlatform() {
	flag.Parse()
	syscall.Umask(0077)
}
func hide(c *exec.Cmd) {}
func tsPath() string   { return "/usr/bin/tailscale" }
func nativeJapanese() bool {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if lang := os.Getenv(key); lang != "" {
			return strings.HasPrefix(lang, "ja")
		}
	}
	return false
}
func alert(s string) { fmt.Fprintln(os.Stderr, nativeText(s)) }
func launchPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, configDir, "open.html")
}
func launchDashboard(url string, show bool) bool {
	path := launchPath()
	if path == "" || os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return false
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".open-*")
	if e != nil {
		return false
	}
	defer os.Remove(f.Name())
	_, e = fmt.Fprintf(f, `<!doctype html><meta name="referrer" content="no-referrer"><meta http-equiv="refresh" content="0; url=%s">`, url)
	if f.Close() != nil || e != nil || os.Rename(f.Name(), path) != nil {
		return false
	}
	launcher = path
	if show && !*headless && (os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "") {
		if c := cmd("xdg-open", path); c.Start() == nil {
			go c.Wait()
			return true
		}
	}
	fmt.Println(nativeText("管理画面は ~/.config/remote-browser-linux-trial/open.html をこのPCで開いてください。ファイルは共有しないでください。"))
	return true
}
func cleanupLauncher() {
	if launcher != "" {
		os.Remove(launcher)
	}
}
func reopen(_ string) bool { return false }
func (a *app) watchExit() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		select {
		case <-sig:
			select {
			case a.actions <- action{Op: "exit"}:
			case <-a.done:
			}
		case <-a.done:
		}
		signal.Stop(sig)
	}()
}

// Verify the kernel socket owner, not a user-supplied proxy header.
// Shared mode also checks the active Serve URL. Non-root proxies fail closed.
func tailscalePeer(remote string) bool {
	addr, e := netip.ParseAddrPort(remote)
	if e != nil || addr.Addr().String() != "127.0.0.1" {
		return false
	}
	data, e := os.ReadFile("/proc/net/tcp")
	if e != nil {
		return false
	}
	return rootLoopback(data, int(addr.Port()))
}
func rootLoopback(data []byte, port int) bool {
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) > 9 && f[1] == fmt.Sprintf("0100007F:%04X", port) && f[2] == fmt.Sprintf("0100007F:%04X", 18770) && f[3] == "01" && f[7] == "0" && f[9] != "0" {
			return true
		}
	}
	return false
}
func dockerSocket() string       { return "unix:///run/user/" + strconv.Itoa(os.Getuid()) + "/docker.sock" }
func workerSecret(string) string { return "" }

func dedicatedSocket() string {
	if os.Getenv("RBR_TRIAL_TAILNET") == "1" {
		return "/run/user/" + strconv.Itoa(os.Getuid()) + "/rbr-v10/tailscaled.sock"
	}
	return ""
}

func startupFailure(string) string {
	return "配信を起動できません。旧版が停止しているか確認してください。"
}

func restrictFile(path string) error { return os.Chmod(path, 0600) }
func detach(c *exec.Cmd)             { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
