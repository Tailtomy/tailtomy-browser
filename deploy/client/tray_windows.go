package main

import (
	_ "embed"
	"runtime"
	"syscall"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")

// Win32 uses distinct layouts for the window class, message and notification icon.
type trayClass struct {
	style                              uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
}
type trayPoint struct{ x, y int32 }
type trayMessage struct {
	window  uintptr
	message uint32
	w, l    uintptr
	time    uint32
	pt      trayPoint
	private uint32
}
type trayIcon struct {
	size                uint32
	window              uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, mask         uint32
	info                [256]uint16
	version             uint32
	title               [64]uint16
	infoFlags           uint32
	guid                [16]byte
	balloon             uintptr
}

//go:embed tray.png
var trayPNG []byte

func trayLogo() uintptr {
	h, _, _ := user32.NewProc("CreateIconFromResourceEx").Call(
		uintptr(unsafe.Pointer(&trayPNG[0])), uintptr(len(trayPNG)), 1, 0x00030000, 32, 32, 0)
	return h
}

func (a *app) trayMenu(hwnd uintptr) {
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer user32.NewProc("DestroyMenu").Call(menu)
	add := func(id uintptr, label string, enabled bool) {
		flags := uintptr(0)
		if !enabled {
			flags = 1
		}
		user32.NewProc("AppendMenuW").Call(menu, flags, id, uintptr(unsafe.Pointer(wide(nativeText(label)))))
	}
	state := a.current().State
	add(1, "管理画面を開く", true)
	add(2, "配信設定を開く", true)
	user32.NewProc("AppendMenuW").Call(menu, 0x800, 0, 0)
	add(3, "共有だけ停止", state == "shared" || state == "waiting")
	add(4, "配信と共有を停止して終了", state != "closing")
	var p trayPoint
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	user32.NewProc("SetForegroundWindow").Call(hwnd)
	id, _, _ := user32.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(p.x), uintptr(p.y), 0, hwnd, 0)
	user32.NewProc("PostMessageW").Call(hwnd, 0, 0, 0)
	switch id {
	case 1:
		openBrowser(origin + "/#" + a.key)
	case 2:
		openBrowser(origin + "/?settings#" + a.key)
	case 3:
		go a.trayAction("stop")
	case 4:
		ok, _, _ := user32.NewProc("MessageBoxW").Call(hwnd, uintptr(unsafe.Pointer(wide(nativeText("配信と共有を停止して終了しますか？")))), uintptr(unsafe.Pointer(wide("Tailtomy Browser"))), 0x124)
		if ok == 6 {
			go a.trayAction("exit")
		}
	}
}

func (a *app) trayAction(op string) {
	select {
	case a.actions <- action{Op: op}:
	case <-a.done:
	}
}

func (a *app) tray() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const callback = 0x8001
	notify := syscall.NewLazyDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	restored, _, _ := user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	var n trayIcon
	update := func(op uintptr) bool { r, _, _ := notify.Call(op, uintptr(unsafe.Pointer(&n))); return r != 0 }
	proc := syscall.NewCallback(func(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
		switch {
		case msg == callback && w == 1:
			switch l {
			case 0x202:
				openBrowser(origin + "/#" + a.key)
			case 0x205, 0x7b:
				a.trayMenu(hwnd)
			}
			return 0
		case restored != 0 && uintptr(msg) == restored && n.window != 0:
			update(0)
			return 0
		case msg == 0x10:
			user32.NewProc("DestroyWindow").Call(hwnd)
			return 0
		case msg == 2:
			update(2)
			user32.NewProc("PostQuitMessage").Call(0)
			return 0
		}
		result, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, uintptr(msg), w, l)
		return result
	})
	instance, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	class := trayClass{proc: proc, instance: instance, name: wide("RBRRemoteTray")}
	atom, _, _ := user32.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&class)))
	if atom == 0 {
		return
	}
	defer user32.NewProc("UnregisterClassW").Call(atom, instance)
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(0, atom, 0, 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		return
	}
	n = trayIcon{size: uint32(unsafe.Sizeof(n)), window: hwnd, id: 1, flags: 7, callback: callback, icon: trayLogo()}
	if n.icon != 0 {
		defer user32.NewProc("DestroyIcon").Call(n.icon)
	} else {
		n.icon, _, _ = user32.NewProc("LoadIconW").Call(0, 32512)
	}
	copy(n.tip[:], syscall.StringToUTF16(nativeText("Tailtomy Browser　右クリックで設定・停止")))
	if !update(0) {
		user32.NewProc("DestroyWindow").Call(hwnd)
		return
	}
	go func() { <-a.done; user32.NewProc("PostMessageW").Call(hwnd, 0x10, 0, 0) }()
	var msg trayMessage
	for {
		r, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&msg)))
		user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
	}
}
