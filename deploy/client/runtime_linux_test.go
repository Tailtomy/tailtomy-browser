package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLinuxRuntime(t *testing.T) {
	if _, e := chooseGPU("/dev/null", 0); e == nil {
		t.Fatal("unsafe GPU")
	}
	if _, e := chooseGPU("/dev/dri/renderD999999", 0); e == nil {
		t.Fatal("missing GPU")
	}
	cfg := presets[0]
	auto := strings.Join(runArgs(cfg, "", "/tmp/clock.html", "none"), " ")
	if !strings.Contains(auto, "SELKIES_ENABLE_RESIZE=true|locked") || strings.Contains(auto, "SELKIES_MANUAL_") {
		t.Fatal("automatic resolution conflict")
	}
	cfg.FixedResolution = true
	args := strings.Join(runArgs(cfg, "/dev/dri/renderD128", "/tmp/clock.html", "none"), " ")
	for _, s := range []string{"--hostname " + trialName, "--kiosk file:///opt/rbr-test.html", "--network none", "--pull=never", "SELKIES_ENABLE_RESIZE=false|locked", "SELKIES_MANUAL_RESOLUTION=true|locked", "SELKIES_MANUAL_WIDTH=808", "SELKIES_MANUAL_HEIGHT=1368", "SELKIES_FRAMERATE=30", "SELKIES_VIDEO_BITRATE=3000", "SELKIES_ADDR=127.0.0.1", "SELKIES_USE_CPU=false", "/dev/dri/renderD128", trialVolume} {
		if !strings.Contains(args, s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"SELKIES_ENABLE_RESIZE=true", "SELKIES_FRAMERATE=30-", "SELKIES_VIDEO_BITRATE=3000-", "SELKIES_RATE_CONTROL_MODE=", "--disable-background-networking", "--start-maximized", "--privileged", "docker.sock", "-p ", "outside-test", "/home/", "PASSWORD="} {
		if strings.Contains(args, s) {
			t.Fatal(s)
		}
	}
	if !strings.HasPrefix(qr("https://example.invalid/play/"), "data:image/png;base64,") {
		t.Fatal("QR")
	}
}
func TestEncoderNegotiation(t *testing.T) {
	cfg := presets[1]
	for _, mode := range []string{"auto", "cpu"} {
		cfg.Encoding = mode
		args := strings.Join(instanceArgs(cfg, "", "/tmp/clock.html", "none", "test", "test"), " ")
		if strings.Contains(args, "SELKIES_ENCODER=") || !strings.Contains(args, "SELKIES_USE_CPU="+map[string]string{"auto": "false", "cpu": "true"}[mode]) {
			t.Fatal("encoder restrictions")
		}
	}
}

func TestTrialOffline(t *testing.T) {
	if os.Getenv("RBR_TEST_PRIVATE_CONTAINER") != "1" {
		t.Skip("explicit isolated integration test")
	}
	suffix, err := randomSecret()
	if err != nil {
		t.Fatal(err)
	}
	original := trialVolume
	trialVolume = "rbr-v10-check-" + suffix[:14]
	defer func() {
		if label, _ := dockerOutput(5*time.Second, "volume", "inspect", "--format", `{{index .Labels "remote-browser.linux-trial"}}`, trialVolume); label == "v10" {
			if _, e := dockerOutput(5*time.Second, "volume", "rm", trialVolume); e != nil {
				t.Error("temporary volume cleanup")
			}
		}
		trialVolume = original
	}()
	a := &app{actions: make(chan action, 2), done: make(chan struct{})}
	a.loadSettings(t.TempDir() + "/stream.json")
	a.saved = presets[0]
	a.saved.AuthMode = "tailscale"
	a.saved.AutoStart = true
	a.saved.Online = os.Getenv("RBR_TEST_PUBLIC_HTTPS") == "1"
	go a.run()
	defer func() {
		a.actions <- action{Op: "exit"}
		select {
		case <-a.done:
		case <-time.After(40 * time.Second):
			t.Fatal("shutdown timeout")
		}
	}()
	wait := func(state string) {
		for i := 0; i < 170; i++ {
			v := a.current()
			if v.State == state {
				return
			}
			if v.State == "error" || v.State == "install" {
				t.Fatal(v.State, v.Message)
			}
			time.Sleep(500 * time.Millisecond)
		}
		t.Fatal("timeout", a.current().State)
	}
	wait("local")
	probe, err := os.ReadFile("policy_check_test.py")
	if err != nil {
		t.Fatal(err)
	}
	if result, err := dockerOutput(9*time.Second, "exec", "--user", "abc", a.backendID, "python3", "-c", string(probe)); err != nil || result != "disabled" {
		t.Fatal("effective Selkies settings", result, err)
	}
	check, err := dockerOutput(6*time.Second, append([]string{"exec", "--user", "abc", a.backendID, "python3", "-c", `import pathlib,sys
expected={v.encode() for v in sys.argv[1:]}
seen=0
for path in pathlib.Path("/proc").glob("[0-9]*/comm"):
    try:
        if path.read_text().strip() != "selkies": continue
        env=set((path.parent/"environ").read_bytes().split(bytes([0])))
    except FileNotFoundError:
        continue
    missing=expected-env
    if missing: sys.exit("Missing "+",".join(v.split(b"=")[0].decode() for v in missing))
    seen+=1
if not seen: sys.exit("no Selkies process")
print("policy present")`}, streamPolicy()...)...)
	if err != nil || check != "policy present" {
		t.Fatal("Selkies policy", check, err)
	}
	a.Lock()
	cookie := a.displayKey
	a.Unlock()
	get := func(path string, auth bool) []byte {
		r, _ := http.NewRequest("GET", gateway+path, nil)
		if auth {
			r.AddCookie(&http.Cookie{Name: localCookie, Value: cookie})
		}
		r.Header.Set("X-RBR-Play", "1")
		c := http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{Proxy: nil}}
		res, e := c.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if (!auth && res.StatusCode != 403) || (auth && res.StatusCode != 200) {
			t.Fatal(path, res.StatusCode)
		}
		b, _ := io.ReadAll(res.Body)
		return b
	}
	get("/play/", false)
	get("/play/", true)
	get("/play/data", true)
	if len(get("/", true)) < 100 {
		t.Fatal("missing stream page")
	}
	h, e := net.DialTimeout("tcp", "127.0.0.1:18770", time.Second)
	if e != nil {
		t.Fatal(e)
	}
	defer h.Close()
	h.SetDeadline(time.Now().Add(8 * time.Second))
	fmt.Fprintf(h, "GET /api/websockets HTTP/1.1\r\nHost: 127.0.0.1:18770\r\nOrigin: %s\r\nCookie: %s=%s\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n", gateway, localCookie, cookie)
	line, _ := bufio.NewReader(h).ReadString('\n')
	if !strings.Contains(line, "101") {
		t.Fatal("websocket handshake", line)
	}
	h.Close()
	var prev int64
	for i := 0; i < 18; i++ {
		var s struct{ Captured int64 }
		json.Unmarshal(get("/play/monitor", true), &s)
		if prev != 0 && s.Captured > prev {
			frame := get("/play/preview", true)
			im, err := png.Decode(bytes.NewReader(frame))
			if err != nil {
				t.Fatal(err)
			}
			if im.Bounds().Dx() != 270 || im.Bounds().Dy() != 456 {
				t.Fatal("unexpected preview dimensions", im.Bounds())
			}
			t.Log("preview dimensions", im.Bounds())
			r, g, b, _ := im.At(4, 4).RGBA()
			t.Log("clock background corner", r>>8, g>>8, b>>8)
			if online {
				result, err := dockerOutput(18*time.Second, "exec", "--user", "abc", a.backendID, "python3", "-c", `import http.client,ssl
c=http.client.HTTPSConnection("example.com",timeout=13)
c.request("GET","/",headers={"Host":"example.com"})
print(c.getresponse().status)`)
				if err != nil || result != "200" {
					t.Error("public probe", result, err)
				} else {
					t.Log("public HTTPS 200")
				}
			}
			if len(frame) < 1024 {
				t.Fatal("no preview")
			}
			t.Log("HTTP 200, unauthenticated 403, WebSocket 101, two previews; interval ms", s.Captured-prev)
			report, e := dockerOutput(5*time.Second, "exec", "--user", "abc", a.backendID, "python3", "-c", `import pathlib,os
proc=[p for p in pathlib.Path("/proc").glob("[0-9]*/comm") if p.read_text().strip()=="chromium"]
print("chromium",len(proc),"gpu",any(os.path.realpath(fd)=="/dev/dri/renderD128" for p in proc for fd in (p.parent/"fd").glob("*")))`)
			if e != nil || strings.Contains(report, "chromium 0 ") {
				t.Fatal("browser", report)
			}
			t.Log(report)
			if !online {
				for _, op := range []string{"scrollLeft", "scrollRight", "reload"} {
					if err := a.player.history(context.Background(), op); err != nil {
						t.Fatal(op, err)
					}
				}
				t.Log("offline scroll and reload OK")
			}
			return
		}
		prev = s.Captured
		time.Sleep(time.Second)
	}
	t.Fatal("preview not updating")
}

func TestOutboundPolicy(t *testing.T) {
	rules := guardScript([]netip.Prefix{netip.MustParsePrefix("8.8.8.8/24")})
	for _, block := range []string{"8.8.8.0/24", "100.64.0.0/10", "10.0.0.0/8", "172.16.0.0/12", "169.254.0.0/16", "192.168.0.0/16"} {
		if !strings.Contains(rules, "-d "+block+" -j REJECT") {
			t.Fatal(block)
		}
	}
	if !strings.HasSuffix(rules, "iptables -A OUTPUT -o eth0 -j ACCEPT\n") || strings.Contains(rules, "--dport") {
		t.Fatal("public network")
	}
	args := strings.Join(runArgs(presets[0], "", "/tmp/clock.html", "container:test"), " ")
	if !strings.Contains(args, "--network container:test --cap-drop=NET_RAW") {
		t.Fatal("namespace")
	}
	for _, flag := range []string{"--hostname", "--cap-add", "--proxy", "--disable-quic", "--disable-background-networking", "rbr-outbound"} {
		if strings.Contains(args, flag) {
			t.Fatal(flag)
		}
	}
}
func TestProxyPeer(t *testing.T) {
	row := "0: 0100007F:ABCD 0100007F:4952 01 0000 00 00 0 0 12345"
	if !rootLoopback([]byte(row), 43981) || rootLoopback([]byte(strings.Replace(row, " 0 0 ", " 1000 0 ", 1)), 43981) {
		t.Fatal("root connection")
	}
}

func TestLinuxSandbox(t *testing.T) {
	args := strings.Join(runArgs(presets[0], "", "/tmp/clock.html", "none"), " ")
	for _, s := range []string{"--security-opt seccomp=/tmp/seccomp.json", "/usr/bin/wrapped-chromium,readonly", "/etc/chromium/policies/managed/rbr.json,readonly"} {
		if !strings.Contains(args, s) {
			t.Fatal("missing protection", s)
		}
	}
	for _, s := range []string{"--no-sandbox", "--disable-seccomp-filter-sandbox", "--password-store=basic", "--privileged", "--cap-add", "seccomp=unconfined", "--remote-debugging"} {
		if strings.Contains(args+string(browserLauncher), s) {
			t.Fatal(s)
		}
	}
	var policy map[string]any
	if json.Unmarshal(browserPolicy, &policy) != nil || policy["PasswordManagerEnabled"] != false {
		t.Fatal("password manager must be disabled")
	}
	var profile struct {
		DefaultAction string
		Syscalls      []struct {
			Names           []string
			Action, Comment string
			Args            []struct {
				Index, Value int
				Op           string
			}
		}
	}
	if json.Unmarshal(browserSeccomp, &profile) != nil || profile.DefaultAction != "SCMP_ACT_ERRNO" {
		t.Fatal("invalid seccomp default")
	}
	want := map[int]string{0x10000011: "clone", 0x10000000: "unshare", 0x70000011: "clone", 0x20000011: "clone"}
	for _, rule := range profile.Syscalls {
		if !strings.HasPrefix(rule.Comment, "remote-browser") {
			continue
		}
		if rule.Action != "SCMP_ACT_ALLOW" || len(rule.Names) != 1 || len(rule.Args) != 1 {
			t.Fatal("unexpected scope")
		}
		a := rule.Args[0]
		if a.Index != 0 || a.Op != "SCMP_CMP_EQ" || want[a.Value] != rule.Names[0] {
			t.Fatal("unexpected namespace permission")
		}
		delete(want, a.Value)
	}
	if len(want) > 0 {
		t.Fatal("missing namespace permission")
	}
}

func TestBrowserModeFlags(t *testing.T) {
	for mode, flag := range map[string]string{"kiosk": "--kiosk", "fullscreen": "--start-fullscreen"} {
		cfg := presets[1]
		cfg.BrowserMode = mode
		args := strings.Join(runArgs(cfg, "/dev/dri/renderD128", "/tmp/clock.html", "none"), " ")
		if !strings.Contains(args, flag+" file:///opt/rbr-test.html") || strings.Count(args, "--kiosk")+strings.Count(args, "--start-fullscreen") != 1 {
			t.Fatal(mode)
		}
	}
}

func TestReceiverAudioSwitch(t *testing.T) {
	for _, cfg := range presets {
		if !cfg.Audio {
			t.Fatal("audio default")
		}
		for _, enabled := range []bool{true, false} {
			cfg.Audio = enabled
			args := strings.Join(runArgs(cfg, "", "/tmp/clock.html", "none"), " ")
			want := "SELKIES_AUDIO_ENABLED=true "
			if !enabled {
				want = "SELKIES_AUDIO_ENABLED=false|locked "
			}
			if !strings.Contains(args, want) || !strings.Contains(args, "SELKIES_MICROPHONE_ENABLED=false|locked") {
				t.Fatal("audio policy")
			}
		}
	}
}
