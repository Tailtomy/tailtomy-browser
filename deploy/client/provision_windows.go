package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func psPath() string {
	return filepath.Join(filepath.Dir(wslPath()), "WindowsPowerShell", "v1.0", "powershell.exe")
}

const emptyLxss = `
$ErrorActionPreference='Stop'
$key='HKCU:\Software\Microsoft\Windows\CurrentVersion\Lxss'
if (!(Test-Path $key) -or @(Get-ChildItem $key).Count -eq 0) {'empty'}`

// Elevate only Windows' own installer, never the dashboard or a user-supplied command.
const setupWSL = `
$ErrorActionPreference='Stop'
$p=Start-Process -FilePath (Join-Path ([Environment]::SystemDirectory) 'wsl.exe') -ArgumentList '--install','--no-distribution' -Verb RunAs -WindowStyle Hidden -PassThru -Wait
exit $p.ExitCode`

const cloudConfig = `#cloud-config
users:
  - name: rbr
    shell: /bin/bash
    lock_passwd: true
    sudo: false
write_files:
  - path: /etc/wsl.conf
    append: true
    content: |

      [user]
      default=rbr
  - path: /etc/remote-browser-instance
    permissions: '0644'
    content: remote-browser-v1
`

func cloudPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".cloud-init", privateUbuntu+".user-data")
}
func selectPrivate(f *pcFacts, list string) bool {
	if f.Ubuntu != "" {
		return false
	}
	v := distroVersion(list, privateUbuntu)
	path := cloudPath()
	data, err := os.ReadFile(path)
	if err == nil && string(data) == cloudConfig && v != "" {
		f.Dedicated = true
		f.Ubuntu = v
		return true
	}
	if v != "" || path == "" || !os.IsNotExist(err) {
		f.Conflict = true
	}
	return false
}
func checkPrivate(limit time.Duration) bool {
	_, ok := probe(cmd(wslPath(), "-d", privateUbuntu, "--cd", "/", "-u", "root", "--exec", "/bin/sh", "-ec", `
test "$(cat /etc/remote-browser-instance)" = remote-browser-v1
test "$(id -u rbr)" -gt 0
test "$(id -gn rbr)" = rbr
`), limit)
	return ok
}
func provisionPC(step string) string {
	if step == "installWSL" {
		err := cmd(psPath(), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", setupWSL).Run()
		if e, ok := err.(*exec.ExitError); ok && e.ExitCode() == 3010 {
			return "作業を保存して Windows を再起動し、同じ exe を開いてください。"
		}
		if err != nil {
			return "WSL の導入がキャンセルされたか、完了しませんでした。Windows の再起動や更新が必要か確認し、再診断してください。"
		}
		return "WSL の導入処理が終了しました。再起動が必要なら作業を保存して Windows を再起動し、同じ exe を開きます。不要なら再診断してください。"
	}
	if step != "createUbuntu" {
		return "診断をやり直してください。"
	}
	// Recheck at the point of consent. Do not write into an existing distribution.
	fresh := inspectPC()
	if fresh.report().Step != "createUbuntu" {
		return "登録状況が変わりました。再診断してください。"
	}
	path := cloudPath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "初期設定用フォルダーを作成できません。"
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return "既存の初期設定を保護するため停止しました。"
	}
	if cmd(wslPath(), "--install", legacyUbuntu, "--name", privateUbuntu, "--no-launch").Run() != nil {
		return "Ubuntu の登録に失敗しました。WSL の更新、ネット接続、ディスク容量を確認してください。既存の登録は削除しません。"
	}
	list, ok := probe(cmd(wslPath(), "--list", "--verbose"), 10*time.Second)
	if !ok || distroVersion(list, privateUbuntu) != "2" {
		return "専用環境の WSL 2 登録を確認できません。自動変換や削除は行いません。"
	}
	config, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "専用の初期設定を作成できません。既存のファイルは上書きしません。"
	}
	_, err = config.WriteString(cloudConfig)
	if closeErr := config.Close(); err != nil || closeErr != nil {
		return "初期設定の保存に失敗しました。"
	}
	// First launch loads cloud-init. Wait for completion before using the new user.
	result, ok := probe(cmd(wslPath(), "-d", privateUbuntu, "--cd", "/", "-u", "root", "--exec", "/usr/bin/cloud-init", "status", "--wait"), 5*time.Minute)
	if !ok || !strings.Contains(result, "done") || !checkPrivate(20*time.Second) {
		return "Ubuntu の初期設定を確認できません。数分後に再診断してください。作成済みの環境は残しています。"
	}
	return ""
}
