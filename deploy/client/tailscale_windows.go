package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Only a verified MSI is passed to Windows Installer. The PowerShell code is
// constant; neither the path nor a remote response is parsed as a command.
const verifyMSI = `
$ErrorActionPreference='Stop'
$s=Get-AuthenticodeSignature -LiteralPath $env:RBR_INSTALLER
if ($s.Status -ne 'Valid') {exit 1}
$who=$s.SignerCertificate.GetNameInfo([System.Security.Cryptography.X509Certificates.X509NameType]::SimpleName,$false)
if ($who -ne 'Tailscale Inc.') {exit 1}
exit 0`

func windowsTailscale() string {
	const failed = "取得できませんでした。ネット接続を確認するか、公式サイトから導入してください。"
	if _, err := os.Stat(tsPath()); !os.IsNotExist(err) {
		return "既存の Tailscale を確認してください。上書きはしません。"
	}
	// Do not replace an existing non-standard installation.
	if _, ok := probe(cmd(psPath(), "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; if (Get-CimInstance Win32_Service -Filter "Name='Tailscale'") {exit 1}; exit 0`), 10*time.Second); !ok {
		return "既存サービスの有無を確認してください。安全のため自動導入を見送りました。"
	}
	client := http.Client{Timeout: 4 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	meta, err := client.Get(tsStable + "?mode=json")
	if err != nil {
		return failed
	}
	url := tsInstallerURL(meta.Body)
	meta.Body.Close()
	if meta.StatusCode != 200 || url == "" {
		return failed
	}
	resp, err := client.Get(url)
	if err != nil {
		return failed
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return failed
	}
	dir, err := os.MkdirTemp("", "rbr-ts-")
	if err != nil {
		return failed
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "tailscale.msi")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return failed
	}
	const max = 256 << 20
	n, err := io.Copy(file, io.LimitReader(resp.Body, max+1))
	if closeErr := file.Close(); err != nil || closeErr != nil || n > max || n == 0 {
		return failed
	}
	// Prevent replacement between signature verification and installation.
	handle, err := syscall.CreateFile(wide(path), syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return failed
	}
	defer syscall.CloseHandle(handle)
	verify := cmd(psPath(), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", verifyMSI)
	verify.Env = append(os.Environ(), "RBR_INSTALLER="+path)
	if verify.Run() != nil {
		return "発行元または署名を確認できなかったため中止しました。公式サイトを確認してください。"
	}
	if _, err = os.Stat(tsPath()); !os.IsNotExist(err) {
		return "インストール済みか確認してください。"
	}
	installer := cmd(filepath.Join(filepath.Dir(wslPath()), "msiexec.exe"), "/i", path, "/norestart")
	installer.SysProcAttr = nil
	if installer.Run() != nil {
		if installer.ProcessState != nil && installer.ProcessState.ExitCode() == 3010 {
			return "作業を保存して Windows を再起動してください。"
		}
		return "インストールがキャンセルされたか、完了しませんでした。再診断してください。"
	}
	return "インストールが完了しました。時計の横の Tailscale アイコンからログインしてください。"
}
