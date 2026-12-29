package main

import (
	"encoding/binary"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Only fixed messages and non-identifying metrics are sent to the panel.
type pcCheck struct {
	Label, Detail string
	OK            bool
}
type pcReport struct {
	Checks                                []pcCheck
	Title, Guide, Command, Packages, Step string
}
type pcFacts struct {
	Build, Product, Arch, RAM, Free int
	Hypervisor, Firmware            *bool
	Pending                         bool
	WSL, Listed                     bool
	Dedicated, Conflict             bool
	WSLVersion                      string
	Ubuntu                          string
	User, Packages                  string
	PackagesOK, GPU                 bool
	Ports                           string
}

func wslText(s string) string {
	if strings.HasPrefix(s, "\xff\xfe") || strings.Contains(s, "\x00") {
		raw := []byte(s)
		units := make([]uint16, len(raw)/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(raw[2*i:])
		}
		s = string(utf16.Decode(units))
	}
	return strings.TrimSpace(strings.TrimPrefix(s, "\ufeff"))
}

// Match the WSL package only. Windows, WSLg and kernel versions are unrelated.
var packageLine = regexp.MustCompile(`(?im)^[ \t]*WSL(?:[ \t]+[^0-9:\r\n：]*)?[:：][ \t]*([0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}(?:\.[0-9]{1,6})?)[ \t\r]*$`)

func wslPackageVersion(output string) string {
	m := packageLine.FindStringSubmatch(wslText(output))
	if m == nil {
		return ""
	}
	return m[1]
}

// Ubuntu's tar-based distribution format requires WSL 2.4.10 or later.
func belowUbuntuMinimum(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) < 3 {
		return false
	}
	for i, min := range []int{2, 4, 10} {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return false
		}
		if n != min {
			return n < min
		}
	}
	return false
}

const privateUbuntu = "remote-browser"
const legacyUbuntu = "Ubuntu-24.04"

func ubuntuVersion(list string) string { return distroVersion(list, legacyUbuntu) }
func distroVersion(list, name string) string {
	for _, line := range strings.Split(wslText(list), "\n") {
		f := strings.Fields(strings.TrimLeft(line, " *\t"))
		if len(f) > 0 && strings.EqualFold(f[0], name) {
			if len(f) > 1 && (f[len(f)-1] == "1" || f[len(f)-1] == "2") {
				return f[len(f)-1]
			}
			return "?"
		}
	}
	return ""
}

var linuxUser = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.-]*$`)

func (f pcFacts) validUser() bool { return f.User != "root" && linuxUser.MatchString(f.User) }
func (f pcFacts) report() *pcReport {
	r := &pcReport{}
	row := func(label, detail string, ok bool) { r.Checks = append(r.Checks, pcCheck{label, detail, ok}) }
	next := func(title, guide, command string) {
		if r.Title == "" {
			r.Title, r.Guide, r.Command = title, guide, command
		}
	}
	if f.Build == 0 || f.Product == 0 || f.Arch == 0 {
		row("Windows", "未確認。対象は Windows 11 x64 です。", false)
	} else if f.Build < 22000 || f.Product != 1 || f.Arch != 9 {
		row("Windows", "動作対象外", false)
		next("対応するPCを確認してください", "Windows 11 x64 が必要です。", "")
	} else {
		row("Windows", fmt.Sprintf("Windows 11 x64 ・ ビルド %d", f.Build), true)
	}
	if f.RAM > 0 {
		row("メモリ", fmt.Sprintf("%.1f GiB", float64(f.RAM)/1024), true)
	} else {
		row("メモリ", "未確認", false)
	}
	if f.Free > 0 {
		row("空き容量", fmt.Sprintf("Windows のユーザードライブ %.1f GiB", float64(f.Free)/1024), true)
	} else {
		row("空き容量", "未確認。Ubuntu の保存先も確認してください。", false)
	}
	if f.Hypervisor != nil && *f.Hypervisor || f.Firmware != nil && *f.Firmware {
		row("仮想化", "有効", true)
	} else if f.Hypervisor != nil && f.Firmware != nil && (f.Ubuntu != "2" || f.User == "") {
		row("仮想化", "無効の可能性があります。", false)
		next("CPUの仮想化を確認してください", "タスク マネージャーの「パフォーマンス」→「CPU」で仮想化を確認し、無効ならメーカーの手順で有効にしてください。", "")
	} else {
		row("仮想化", "未確認。Ubuntu の起動結果も参照してください。", false)
	}
	if f.Pending {
		row("再起動", "Windows に再起動待ちの項目があります。", false)
		if (f.Ubuntu == "" && (!f.WSL || !f.Listed)) || (f.Ubuntu == "2" && f.User == "") {
			next("Windowsの再起動を確認してください", "作業を保存して再起動し、同じ exe を開いてください。WSL 以外の更新が原因の場合もあります。", "")
		}
	}
	name := legacyUbuntu
	if f.Dedicated {
		name = privateUbuntu
	}
	if f.Conflict {
		row("専用環境", "登録名または初期設定が競合しています", false)
		next("専用 Ubuntu を確認してください", "既存の登録や初期設定を保護するため停止しました。作成直後なら数分待って再診断してください。登録やファイルは削除しないでください。", "wsl --list --verbose")
		return r
	}
	if f.WSLVersion != "" {
		row("WSL", f.WSLVersion, !belowUbuntuMinimum(f.WSLVersion))
	} else if f.WSL || f.Ubuntu != "" {
		row("WSL", "本体の応答あり", true)
	} else {
		row("WSL", "未導入または応答なし", false)
		if r.Title == "" {
			r.Step = "installWSL"
		}
		next("WSL 2 を準備してください", "Windows の管理者確認が表示されます。WSL 本体のみを導入します。再起動を求められたら作業を保存して再起動し、同じ exe を開いてください。", "")
	}
	switch f.Ubuntu {
	case "":
		if belowUbuntuMinimum(f.WSLVersion) {
			next("WSL を更新してください", "専用 Ubuntu の新規作成には WSL 2.4.10 以上が必要です。更新後に再診断してください。", "wsl --update")
		} else if f.WSL && f.Listed && f.WSLVersion == "" {
			row("WSL バージョン", "取得できませんでした", false)
			next("WSL のバージョンを確認できません", "再診断してください。続く場合は次のコマンドで WSL 本体のバージョンを確認してください。", "wsl --version")
		} else if f.Listed {
			row("Ubuntu", "Ubuntu-24.04 が未登録", false)
			if r.Title == "" {
				r.Step = "createUbuntu"
			}
			next("専用 Ubuntu を作成します", "Ubuntu 24.04 を remote-browser という名前でダウンロードし、配信用の一般ユーザーを作成します。数分かかることがあります。", "")
		} else {
			row("Ubuntu", "登録状況を確認できません", false)
			next("WSL の登録状況を確認してください", "PowerShell で一覧を確認し、再診断してください。", "wsl --list --verbose")
		}
	case "1":
		row("Ubuntu", name+" ・ WSL 1", false)
		next("WSL 2 が必要です", "既存の Ubuntu をバックアップし、Microsoft の手順で WSL 2 への変換を確認してください。自動変換は行いません。", "wsl --list --verbose")
	case "2":
		row("Ubuntu", name+" ・ WSL 2", true)
		if !f.validUser() {
			row("ユーザー", "一般ユーザーでの起動を確認できません", false)
			next("Ubuntu の初期設定を確認してください", "PowerShell で次を実行し、初回設定を完了してください。root で開く場合は既定ユーザーを一般ユーザーに変更してください。", "wsl -d "+name)
		} else {
			row("ユーザー", "一般ユーザーで起動", true)
			if f.GPU {
				row("GPU", "仮想GPUデバイスあり。描画性能は未測定です。", true)
			} else {
				row("GPU", "仮想GPUを確認できません。Windows のGPUドライバーを確認してください。", false)
			}
			if !f.PackagesOK {
				row("配信ソフト", "構成を確認できません", false)
				next("Ubuntu の環境を確認してください", "Ubuntu 24.04 x86-64 が正常に起動することを確認して再診断してください。", "wsl -d "+name)
			} else if f.Packages != "" {
				row("配信ソフト", "追加が必要です", false)
			} else {
				row("配信ソフト", "必須パッケージを確認しました", true)
			}
		}
	default:
		row("Ubuntu", "WSL の世代を判定できません", false)
		next("Ubuntu の VERSION を確認してください", name+" の VERSION が 2 であることを確認し、再診断してください。", "wsl --list --verbose")
	}
	if f.Ports != "" {
		row("PC内通信", "利用不可 ・ "+f.Ports, false)
		next("配信用ポートを確認してください", "旧版の配信や共有が残っていれば終了してください。ほかのアプリは自動停止しません。", "")
	} else {
		row("PC内通信", "配信 18768 ・ 中継 18770 を使用可能", true)
	}
	if r.Title == "" && f.Packages != "" {
		r.Packages = f.Packages
		next("配信ソフトを準備しましょう", "このPCの "+name+" に不足しているソフトを追加します。内容を確認してから進めてください。", "")
	}
	return r
}

func (a *app) setupPC(inspect func() pcFacts, install func() error, provision func(string) string) (string, bool) {
	var notice string
	failed := false
	for {
		a.show(view{State: "busy", Message: "PC環境を診断しています。Ubuntu が登録済みの場合は起動して確認します。"})
		f := inspect()
		r := f.report()
		if notice != "" {
			r.Title = "セットアップを確認してください"
			r.Guide = notice
			r.Step, r.Command, r.Packages = "", "", ""
			notice = ""
		}
		if failed && r.Packages != "" {
			r.Title = "ソフトの追加が完了していません"
			r.Guide = "ネット接続と Ubuntu のパッケージ管理を確認し、再診断または再試行してください。"
		}
		a.Lock()
		a.pc = r
		a.Unlock()
		if r.Title == "" {
			return f.User, true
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
			if x.Consent && r.Step != "" && x.Op == r.Step {
				msg := "専用 Ubuntu を作成しています。初期設定が終わるまでお待ちください。"
				if x.Op == "installWSL" {
					msg = "Windows の確認画面で許可してください。WSL を準備しています。"
				}
				a.show(view{State: "busy", Message: msg})
				notice = provision(x.Op)
				break
			}
			if x.Op == "install" && x.Consent && r.Packages != "" {
				a.show(view{State: "busy", Message: "Ubuntu に必要なソフトを追加しています。完了後に再診断します。"})
				failed = install() != nil
				break
			}
		}
	}
}
