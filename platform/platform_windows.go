//go:build windows

package platform

import (
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	shell32              = syscall.NewLazyDLL("shell32.dll")
	procGetLastInputInfo = user32.NewProc("GetLastInputInfo")
	procGetTickCount     = kernel32.NewProc("GetTickCount")

	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procGetDesktopWindow    = user32.NewProc("GetDesktopWindow")
	procGetShellWindow      = user32.NewProc("GetShellWindow")
	procGetWindowRect2      = user32.NewProc("GetWindowRect")
	procGetWindowLong       = user32.NewProc("GetWindowLongW")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procGetClassNameW       = user32.NewProc("GetClassNameW")
	procGetWindowTextW      = user32.NewProc("GetWindowTextW")
)

type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
}

type rect32 struct {
	Left, Top, Right, Bottom int32
}

func IdleSeconds() float64 {
	var lii lastInputInfo
	lii.cbSize = uint32(unsafe.Sizeof(lii))
	r, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&lii)))
	if r == 0 {
		return 0
	}
	tick, _, _ := procGetTickCount.Call()
	idleMs := uint32(tick) - lii.dwTime
	return float64(idleMs) / 1000.0
}

func SystemLanguage() string {
	proc := kernel32.NewProc("GetUserDefaultUILanguage")
	langid, _, _ := proc.Call()
	if uint16(langid)&0x3FF == 0x04 {
		return "zh"
	}
	return "en"
}

func IsFullscreen() bool {
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return false
	}
	shell, _, _ := procGetShellWindow.Call()
	desk, _, _ := procGetDesktopWindow.Call()
	if fg == shell || fg == desk {
		return false
	}

	const gwlStyle = 0xFFFFFFF0  // GWL_STYLE = -16
	const wsCaption = 0x00C00000 // WS_CAPTION = WS_BORDER | WS_DLGFRAME
	style, _, _ := procGetWindowLong.Call(fg, uintptr(gwlStyle))
	if style&wsCaption != 0 {
		return false
	}

	var r rect32
	ret, _, _ := procGetWindowRect2.Call(fg, uintptr(unsafe.Pointer(&r)))
	if ret == 0 {
		return false
	}

	sw, _, _ := procGetSystemMetrics.Call(0) // SM_CXSCREEN
	sh, _, _ := procGetSystemMetrics.Call(1) // SM_CYSCREEN

	return r.Left <= 0 && r.Top <= 0 &&
		r.Right >= int32(sw) && r.Bottom >= int32(sh)
}

func IsDesktopShowing() bool {
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return true
	}
	shell, _, _ := procGetShellWindow.Call()
	desk, _, _ := procGetDesktopWindow.Call()
	if fg == shell || fg == desk {
		return true
	}

	buf := make([]uint16, 256)
	procGetClassNameW.Call(fg, uintptr(unsafe.Pointer(&buf[0])), 256)
	className := syscall.UTF16ToString(buf)
	switch className {
	case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd":
		return true
	}

	titleBuf := make([]uint16, 64)
	procGetWindowTextW.Call(fg, uintptr(unsafe.Pointer(&titleBuf[0])), 64)
	title := syscall.UTF16ToString(titleBuf)
	if title == "PixelPet" {
		return true
	}

	return false
}
