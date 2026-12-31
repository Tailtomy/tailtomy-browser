package main

import (
	"bytes"
	"compress/zlib"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os/exec"
	"strings"
	"time"
)

const configDir = "remote-browser"
const platformName = "WINDOWS"
const startInfo = "配信用ソフトを専用環境に準備し、Ubuntuの管理者権限で一時的な仮想画面とLANから隔離した専用ネットワークを作成します。配信はこのPC内で始まります。"

func (a *app) backendTransport() *http.Transport { return &http.Transport{Proxy: nil} }
func cleanupLauncher()                           {}
func configurePlatform()                         { installTailscale = windowsTailscale }

//go:embed dependencies.sh
var dependencies string

//go:embed prepare.sh
var prepare string

//go:embed session.py
var python string

//go:embed windows_net.py
var windowsNetwork string

//go:embed windows_files.py
var windowsFiles string

// Keep the WSL invocation below the Windows command line limit.
func packedPython(code string) string {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	w.Write([]byte(code))
	w.Close()
	return "import base64,zlib;exec(zlib.decompress(base64.b64decode('" + base64.StdEncoding.EncodeToString(buf.Bytes()) + "')))"
}

const mount = `set -eu
echo BOOT MOUNT
/usr/bin/mount -t tmpfs -o mode=1777,nosuid,nodev,noexec tmpfs /tmp
mkdir -m 1777 /tmp/.X11-unix
# The parent directory may be absent on a clean Chrome install. The files
# below are created only inside the private mount, never in the global tree.
ext=/usr/share/google-chrome/extensions
mkdir -p "$ext"
if [ -z "$(ls -A "$ext")" ]; then
/usr/bin/mount -t tmpfs -o mode=0755,nosuid,nodev,noexec tmpfs "$ext"
printf '%s' "$4" | /usr/bin/base64 -d > "$ext/reader.crx"
printf '%s' "$5" | /usr/bin/base64 -d > "$ext/$6.json"
chmod 0644 "$ext/reader.crx" "$ext/$6.json"
fi
exec /usr/bin/python3 -I -c "$7" "$1" "$2" "$3" "$8" "$9"`

var activeDistro = legacyUbuntu // Only selected by the launcher before starting the session.

func wsl(root bool, args ...string) *exec.Cmd {
	base := []string{"-d", activeDistro, "--cd", "/"}
	if root {
		base = append(base, "-u", "root", "--exec", "/usr/bin/env", "-i", "PATH=/usr/sbin:/usr/bin:/sbin:/bin", "HOME=/root", "LANG=C.UTF-8")
	} else {
		if activeDistro == privateUbuntu {
			base = append(base, "-u", "rbr")
		}
		base = append(base, "--exec")
	}
	return cmd(wslPath(), append(base, args...)...)
}
func (a *app) protected() bool {
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Get(a.endpointURL() + "/")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == 401 && strings.HasPrefix(strings.ToLower(res.Header.Get("WWW-Authenticate")), "basic")
}

func (a *app) launch(user string, cfg settings) (*exec.Cmd, func(), error) {
	// Each session sees only its own base in the private mount namespace.
	instanceText := func(text string) string {
		return strings.ReplaceAll(text, "remote-browser-trial", "remote-browser-trial"+a.suffix())
	}
	port := "18768"
	if a.suffix() != "" {
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return nil, nil, err
		}
		port = fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
		listener.Close()
		a.backendURL = "http://127.0.0.1:" + port
	}
	a.show(view{State: "busy", Message: "配信用の環境を準備しています。初回は数分かかります。"})
	if c, e := net.DialTimeout("tcp", "127.0.0.1:"+port, time.Second); e == nil {
		c.Close()
		a.fail("配信ポートが使用中です。旧版を停止してから開き直してください。")
		return nil, nil, nil
	}
	if wsl(false, "/bin/bash", "-ec", instanceText(prepare)).Run() != nil {
		a.fail("SelkiesとQR生成環境の準備に失敗しました。ネットワークを確認してください。")
		return nil, nil, nil
	}
	a.show(view{State: "busy", Message: "仮想画面とブラウザを起動しています。"})
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return nil, nil, errors.New("Windowsのネットワーク情報を取得できません。")
	}
	var local []netip.Prefix
	for _, a := range addresses {
		p, e := netip.ParsePrefix(a.String())
		if e != nil {
			return nil, nil, errors.New("Windowsのネットワーク情報を確認できません。")
		}
		local = append(local, p)
	}
	args := append(streamPolicy(), "/usr/bin/unshare", "--mount", "--pid", "--fork", "--mount-proc", "--propagation", "private", "/bin/sh", "-ec", mount, "sh", user, packedPython(readerPython+"\n"+strings.ReplaceAll(instanceText(python), "18768", port)), cfg.screen(),
		base64.StdEncoding.EncodeToString(readerCRX), base64.StdEncoding.EncodeToString([]byte(readerManifest("/usr/share/google-chrome/extensions/reader.crx"))), strings.TrimSpace(readerID), packedPython(instanceText(windowsFiles+"\n"+windowsNetwork)), windowsRules(local, cfg.Online), fmt.Sprint(a.instance.display))
	return wsl(true, args...), func() {}, nil
}
func (a *app) watchExit()                 { go a.tray() }
func workerSecret(password string) string { return password }

const setupInfo = "Ubuntuの管理者権限を使います。Chromeを追加する場合、Googleの更新用設定が追加されることがあります。"

func startupFailure(stage string) string {
	reason := map[string]string{
		"MOUNT":   "仮想画面のマウント",
		"NET":     "WSLのネットワーク分離",
		"TAP":     "仮想ネットワークの接続（slirp4netns）",
		"RULES":   "LAN遮断ルール（iptables / ip6tables）",
		"DNS":     "専用DNSの準備",
		"USER":    "一般ユーザーへの切り替え",
		"XVFB":    "仮想画面の起動（Xvfb）",
		"DISPLAY": "仮想画面の認証",
		"CONTROL": "Chromeとの制御接続",
		"LOCK":    "配信の二重起動チェック",
		"INPUT":   "配信設定の読み込み",
		"PROFILE": "Chromeプロファイルの使用状況確認",
		"READER":  "専用拡張の準備",
		"AUDIO":   "音声出力の初期化",
		"OPENBOX": "ウィンドウ管理（Openbox）",
		"CHROME":  "隔離したChromeの起動",
		"SELKIES": "Selkiesの起動・認証",
	}[stage]
	if reason == "" {
		return "配信を起動できません。WSLの起動または初期処理で停止しました（WSL）。"
	}
	return "配信を起動できません。" + reason + "で停止しました（" + stage + "）。"
}

func (a *app) prepareAudio(cfg settings) bool {
	if cfg.Audio {
		if wsl(false, "/usr/bin/test", "-x", "/usr/bin/pulseaudio").Run() != nil {
			a.show(view{State: "install", Message: "音声出力用の pulseaudio（配信専用の仮想出力を使用）"})
			for {
				x := a.setupAction(&pcReport{Title: a.current().Message, Packages: "pulseaudio"})
				if x.Op == "exit" {
					return false
				}
				if x.Op == "install" && x.Consent {
					break
				}
			}
			a.show(view{State: "busy", Message: "音声出力を準備しています。"})
			if wsl(true, "DEBIAN_FRONTEND=noninteractive", "/bin/sh", "-ec", "apt-get update && apt-get install -y --no-remove --no-install-recommends pulseaudio").Run() != nil {
				a.fail("音声出力を導入できません。音声なしで起動する場合は終了後にstream.jsonのAudioをfalseにしてください。")
				return false
			}
		}
	}
	return true
}
