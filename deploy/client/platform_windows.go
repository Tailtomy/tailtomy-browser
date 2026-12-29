package main

import (
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000, HideWindow: true}
}
func wslPath() string                            { return filepath.Join(os.Getenv("SystemRoot"), "System32", "wsl.exe") }
func tsPath() string                             { return filepath.Join(os.Getenv("ProgramFiles"), "Tailscale", "tailscale.exe") }
func wide(s string) *uint16                      { p, _ := syscall.UTF16PtrFromString(s); return p }
func launchDashboard(url string, show bool) bool { return !show || openBrowser(url) }
func openBrowser(url string) bool {
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(url))), 0, 0, 1)
	return r > 32
}
func nativeJapanese() bool {
	lang, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	return lang&0x3ff == 0x11
}
func alert(s string) {
	s = nativeText(s)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Tailtomy Browser"))), 0x10)
}

// A second launch requests a new tab in the original Windows session.
// The launch capability never goes to the second process.
func reopen(url string) bool {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	handle, _, err := kernel.NewProc("CreateEventW").Call(0, 0, 0, uintptr(unsafe.Pointer(wide(`Local\remote-browser-trial-v6`))))
	if handle == 0 {
		return false
	}
	if err == syscall.ERROR_ALREADY_EXISTS {
		kernel.NewProc("SetEvent").Call(handle)
		syscall.CloseHandle(syscall.Handle(handle))
		return true
	}
	go func() {
		for {
			s, e := syscall.WaitForSingleObject(syscall.Handle(handle), syscall.INFINITE)
			if s != 0 || e != nil {
				return
			}
			openBrowser(url)
		}
	}()
	return false
}

func dedicatedSocket() string { return "" }

func restrictFile(path string) error {
	u, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil {
		return e
	}
	sd, e := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + u.User.Sid.String() + ")")
	if e != nil {
		return e
	}
	acl, _, e := sd.DACL()
	if e != nil {
		return e
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}
func detach(c *exec.Cmd) { hide(c) }
