package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed security/chromium.sh
var browserLauncher []byte

//go:embed security/chromium-seccomp.json
var browserSeccomp []byte

//go:embed security/browser-policy.json
var browserPolicy []byte

//go:embed security/close.py
var closeBrowser string

//go:embed linux_session.py
var linuxSession string

//go:embed linux_relay.py
var relay string

const image = "lscr.io/linuxserver/chromium@sha256:0f5eaa917f8fbe5cfbf828f7e3951668babf4d9995aa851020d9cbeda31e8bfb"
const trialName = "remote-browser-linux-trial-v10"

var trialVolume = "remote-browser-linux-trial-profile-v10"

const owner = "remote-browser.linux-trial=v10"

func docker(args ...string) *exec.Cmd {
	c := cmd("/usr/bin/docker", append([]string{"--host", dockerSocket()}, args...)...)
	c.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + os.Getenv("HOME"), "LANG=C.UTF-8"}
	return c
}
func dockerOutput(timeout time.Duration, args ...string) (string, error) {
	c := docker(args...)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cc := exec.CommandContext(ctx, c.Path, c.Args[1:]...)
	cc.Env = c.Env
	return output(cc)
}

var renderNode = regexp.MustCompile(`^/dev/dri/renderD[0-9]+$`)

func chooseGPU(path string, wait time.Duration) (string, error) {
	if path == "auto" {
		// The persistent link is created late on some hosts. Never bind a missing file.
		if _, e := os.Stat("/etc/udev/rules.d/99-remote-browser-radeon.rules"); e == nil {
			path = "/dev/dri/remote-browser-render"
		} else {
			nodes, _ := filepath.Glob("/dev/dri/renderD*")
			if len(nodes) == 0 {
				return "", nil
			}
			path = nodes[0]
		}
	}
	if path != "/dev/dri/remote-browser-render" && !renderNode.MatchString(path) {
		return "", errors.New("GPUの指定が不正です。")
	}
	until := time.Now().Add(wait)
	for {
		target, err := filepath.EvalSymlinks(path)
		if err == nil && renderNode.MatchString(target) {
			st, e := os.Stat(target)
			if e == nil && st.Mode()&os.ModeCharDevice != 0 && syscall.Access(target, 6) == nil {
				return target, nil
			}
		}
		if time.Now().After(until) {
			return "", errors.New("GPUの準備を確認できません。権限を確認するか --software で試してください。")
		}
		time.Sleep(500 * time.Millisecond)
	}
}
func runArgs(cfg settings, gpu, fixture, network string) []string {
	return instanceArgs(cfg, gpu, fixture, network, trialName, trialVolume)
}
func instanceArgs(cfg settings, gpu, fixture, network, trialName, trialVolume string) []string {
	displayFlag := "--kiosk"
	if cfg.BrowserMode == "fullscreen" {
		displayFlag = "--start-fullscreen"
	}
	// Chromium prefixes its persistent profile lock with the host name. Keep it stable across container replacements.
	args := []string{"run", "-d", "--rm", "--name", trialName, "--label", owner, "--pull=never", "--network", network, "--cap-drop=NET_RAW", "--shm-size", "1g",
		"--mount", "type=volume,source=" + trialVolume + ",target=/config", "--mount", "type=bind,source=" + fixture + ",target=/opt/rbr-test.html,readonly"}
	dir := filepath.Dir(fixture)
	args = append(args, "--security-opt", "seccomp="+filepath.Join(dir, "seccomp.json"),
		"--mount", "type=bind,source="+filepath.Join(dir, "chromium.sh")+",target=/usr/bin/wrapped-chromium,readonly",
		"--mount", "type=bind,source="+filepath.Join(dir, "policy.json")+",target=/etc/chromium/policies/managed/rbr.json,readonly")
	args = append(args, "--mount", "type=bind,source="+filepath.Join(filepath.Dir(fixture), "reader")+",target=/usr/share/chromium/extensions,readonly")
	if network == "none" {
		args = append(args, "--hostname", trialName)
	}
	if gpu != "" {
		args = append(args, "--mount", "type=bind,source="+gpu+",target=/dev/dri/renderD128", "-e", "DRINODE=/dev/dri/renderD128")
	}
	audioMode := "true"
	if !cfg.Audio {
		audioMode = "false|locked"
	}
	for _, v := range []string{
		"AUTO_GPU=false", "PIXELFLUX_WAYLAND=false", "HARDEN_DESKTOP=true", "NO_WEBCAM=true", "NO_GAMEPAD=true",
		"SELKIES_ADDR=127.0.0.1",
		"SELKIES_AUDIO_ENABLED=" + audioMode, "SELKIES_USE_CPU=" + strconv.FormatBool(cfg.Encoding == "cpu"),
		fmt.Sprintf("SELKIES_VIDEO_BITRATE=%d", cfg.Mbps*1000),
		fmt.Sprintf("SELKIES_FRAMERATE=%d", cfg.FPS), "SELKIES_ENABLE_RESIZE=" + strconv.FormatBool(!cfg.FixedResolution) + "|locked",
		fmt.Sprintf("CHROME_CLI=--user-data-dir=/config/rbr-profile --no-first-run --force-device-scale-factor=%.2f %s file:///opt/rbr-test.html", float64(cfg.Scale)/100, displayFlag),
	} {
		args = append(args, "-e", v)
	}
	if cfg.FixedResolution {
		args = append(args, "-e", "SELKIES_MANUAL_RESOLUTION=true|locked", "-e", "SELKIES_MANUAL_WIDTH="+strconv.Itoa(cfg.Width), "-e", "SELKIES_MANUAL_HEIGHT="+strconv.Itoa(cfg.Height))
	}
	for _, v := range streamPolicy() {
		args = append(args, "-e", v)
	}
	return append(args, image)
}
func (a *app) launch(_ string, cfg settings) (*exec.Cmd, func(), error) {
	a.show(view{State: "busy", Message: "GPUと専用ブラウザを準備しています。"})
	gpu := ""
	var err error
	if !*software {
		gpu, err = chooseGPU(*gpuPath, 20*time.Second)
		if err != nil {
			return nil, nil, err
		}
	}
	dir, err := os.MkdirTemp("/tmp", "rbr-linux-")
	if err != nil {
		return nil, nil, errors.New("作業フォルダーを作成できません。")
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	for name, data := range map[string][]byte{"chromium.sh": browserLauncher, "policy.json": browserPolicy, "seccomp.json": browserSeccomp} {
		path := filepath.Join(dir, name)
		mode := os.FileMode(0644)
		if name == "chromium.sh" {
			mode = 0755
		}
		if err = os.WriteFile(path, data, 0600); err != nil {
			return nil, nil, err
		}
		if err = os.Chmod(path, mode); err != nil {
			return nil, nil, err
		}
	}
	ext := filepath.Join(dir, "reader")
	if err = os.Mkdir(ext, 0755); err != nil {
		return nil, nil, err
	}
	if err = os.Chmod(ext, 0755); err != nil {
		return nil, nil, err
	}
	for name, content := range map[string][]byte{"reader.crx": readerCRX, strings.TrimSpace(readerID) + ".json": []byte(readerManifest("/usr/share/chromium/extensions/reader.crx"))} {
		path := filepath.Join(ext, name)
		if err = os.WriteFile(path, content, 0600); err != nil {
			return nil, nil, err
		}
		if err = os.Chmod(path, 0644); err != nil {
			return nil, nil, err
		}
	}
	fixture := filepath.Join(dir, "clock.html")
	if err = os.WriteFile(fixture, []byte(trial), 0600); err != nil {
		return nil, nil, err
	}
	if err = os.Chmod(fixture, 0644); err != nil {
		return nil, nil, err
	}
	suffix := a.suffix()
	trialVolume := trialVolume + suffix
	name := trialName + suffix
	label, e := dockerOutput(5*time.Second, "volume", "inspect", "--format", `{{index .Labels "remote-browser.linux-trial"}}`, trialVolume)
	if e != nil {
		_, err = dockerOutput(5*time.Second, "volume", "create", "--label", owner, trialVolume)
		if err != nil {
			return nil, nil, errors.New("ブラウザのプロファイルを作成できません。")
		}
		label, err = dockerOutput(5*time.Second, "volume", "inspect", "--format", `{{index .Labels "remote-browser.linux-trial"}}`, trialVolume)
	}
	if label != "v10" {
		err = errors.New("同名の別の保存領域があるため中断しました。")
		return nil, nil, err
	}
	network := "none"
	stopEgress := func() {}
	if cfg.Online {
		network, stopEgress, err = startEgress(name)
		if err != nil {
			return nil, nil, err
		}
	}
	id, e := dockerOutput(40*time.Second, instanceArgs(cfg, gpu, fixture, network, name, trialVolume)...)
	if e != nil || !regexp.MustCompile("^[a-f0-9]{64}$").MatchString(id) {
		stopEgress()
		err = errors.New("配信用コンテナを開始できません。同名の起動済みコンテナやGPU設定を確認してください。")
		return nil, nil, err
	}
	a.backendID = id
	cleanup := func() {
		defer stopEgress()
		// Give the dedicated browser a normal window close before stopping its X server.
		dockerOutput(9*time.Second, "exec", "--user", "abc", id, "python3", "-c", closeBrowser)
		dockerOutput(20*time.Second, "stop", "-t", "10", id)
		os.RemoveAll(dir)
	}
	return docker("exec", "-i", "--user", "abc", id, "python3", "-u", "-c", readerPython+"\n"+linuxSession), cleanup, nil
}

// Only the streaming container's loopback is reachable. Never expose a Selkies TCP port.
func (a *app) backendTransport() *http.Transport {
	id := a.backendID
	return &http.Transport{MaxIdleConnsPerHost: 8, IdleConnTimeout: 30 * time.Second, ResponseHeaderTimeout: 15 * time.Second, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		if id == "" || addr != "127.0.0.1:18768" {
			return nil, errors.New("invalid backend")
		}
		pair, e := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
		if e != nil {
			return nil, e
		}
		host, child := os.NewFile(uintptr(pair[0]), "host"), os.NewFile(uintptr(pair[1]), "stream")
		defer host.Close()
		defer child.Close()
		conn, e := net.FileConn(host)
		if e != nil {
			return nil, e
		}
		c := docker("exec", "-i", "--user", "abc", id, "python3", "-c", relay)
		c.Stdin = child
		c.Stdout = child
		if e = c.Start(); e != nil {
			conn.Close()
			return nil, e
		}
		go c.Wait()
		return conn, nil
	}}
}
func (a *app) protected() bool {
	tr := a.backendTransport()
	defer tr.CloseIdleConnections()
	client := http.Client{Transport: tr, Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := client.Get(local + "/")
	if e != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

func (a *app) prepareAudio(cfg settings) bool { return true }
