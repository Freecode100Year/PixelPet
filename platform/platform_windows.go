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
	procSHQueryUserNotif = shell32.NewProc("SHQueryUserNotificationState")
)

type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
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

func IsFullscreen() bool {
	var state uint32
	r, _, _ := procSHQueryUserNotif.Call(uintptr(unsafe.Pointer(&state)))
	if r != 0 {
		return false
	}
	// QUNS_BUSY=2 (fullscreen app), QUNS_RUNNING_D3D_FULL_SCREEN=3, QUNS_PRESENTATION_MODE=4
	return state >= 2
}
