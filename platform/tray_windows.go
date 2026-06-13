//go:build windows

package platform

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

type TrayEvent int

const (
	TrayToggle TrayEvent = iota
	TrayQuit
)

const (
	wmUser       = 0x0400
	wmTrayMsg    = wmUser + 1
	wmCommand    = 0x0111
	wmLButtonUp  = 0x0202
	wmRButtonUp  = 0x0205
	wmClose      = 0x0010
	wmDestroy    = 0x0002
	wmTrayShutdown = wmUser + 2

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	idiApplication = 32512

	mfString    = 0x00000000
	mfSeparator = 0x00000800

	tpmRightAlign = 0x0008
	tpmBottomAlign = 0x0020

	idToggle uint16 = 1001
	idQuit   uint16 = 1002
)

type notifyIconData struct {
	cbSize           uint32
	_                [4]byte // padding
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	_                [4]byte // padding
	hIcon            uintptr
	szTip            [128]uint16
}

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  uintptr
	lpszClassName uintptr
	hIconSm       uintptr
}

type point struct {
	x, y int32
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

var (
	procRegisterClassEx     = user32.NewProc("RegisterClassExW")
	procCreateWindowEx      = user32.NewProc("CreateWindowExW")
	procDefWindowProc       = user32.NewProc("DefWindowProcW")
	procGetMessage          = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessage     = user32.NewProc("DispatchMessageW")
	procPostMessage         = user32.NewProc("PostMessageW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procLoadIcon            = user32.NewProc("LoadIconW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenu          = user32.NewProc("AppendMenuW")
	procTrackPopupMenuEx    = user32.NewProc("TrackPopupMenuEx")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procShellNotifyIcon     = shell32.NewProc("Shell_NotifyIconW")
)

var (
	trayMu   sync.Mutex
	trayHwnd uintptr
	trayChan chan TrayEvent
	trayNid  *notifyIconData
	trayIcon uintptr
)

var wndProcCb = syscall.NewCallback(trayWndProc)

func trayWndProc(hwnd uintptr, umsg uint32, wParam, lParam uintptr) uintptr {
	switch umsg {
	case wmTrayMsg:
		switch uint32(lParam) {
		case wmLButtonUp:
			sendTrayEvent(TrayToggle)
		case wmRButtonUp:
			showTrayMenu(hwnd)
		}
		return 0
	case wmCommand:
		switch uint16(wParam) {
		case idToggle:
			sendTrayEvent(TrayToggle)
		case idQuit:
			sendTrayEvent(TrayQuit)
		}
		return 0
	case wmTrayShutdown:
		trayMu.Lock()
		nid := trayNid
		trayNid = nil
		trayMu.Unlock()
		if nid != nil {
			procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(nid)))
		}
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, uintptr(umsg), wParam, lParam)
	return ret
}

func sendTrayEvent(e TrayEvent) {
	select {
	case trayChan <- e:
	default:
	}
}

func showTrayMenu(hwnd uintptr) {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	show, _ := syscall.UTF16PtrFromString("显示/隐藏")
	quit, _ := syscall.UTF16PtrFromString("退出")
	procAppendMenu.Call(hMenu, mfString, uintptr(idToggle), uintptr(unsafe.Pointer(show)))
	procAppendMenu.Call(hMenu, mfSeparator, 0, 0)
	procAppendMenu.Call(hMenu, mfString, uintptr(idQuit), uintptr(unsafe.Pointer(quit)))

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)
	procTrackPopupMenuEx.Call(hMenu, tpmRightAlign|tpmBottomAlign, uintptr(pt.x), uintptr(pt.y), hwnd, 0)
	procPostMessage.Call(hwnd, 0, 0, 0) // WM_NULL: required after TrackPopupMenu
	procDestroyMenu.Call(hMenu)
}

func RunTray(tooltip string) <-chan TrayEvent {
	trayChan = make(chan TrayEvent, 4)
	go runTrayLoop(tooltip)
	return trayChan
}

func runTrayLoop(tooltip string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	className, _ := syscall.UTF16PtrFromString("PixelPetTray")

	var wc wndClassExW
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	wc.lpfnWndProc = wndProcCb
	wc.lpszClassName = uintptr(unsafe.Pointer(className))
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	hwndMessageParent := ^uintptr(2) // HWND_MESSAGE = (HWND)-3
	hwnd, _, _ := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		0,
		0, 0, 0, 0, 0,
		hwndMessageParent,
		0, 0, 0,
	)
	if hwnd == 0 {
		return
	}

	trayMu.Lock()
	trayHwnd = hwnd
	trayMu.Unlock()

	icon, _, _ := procLoadIcon.Call(0, idiApplication)
	trayIcon = icon

	nid := &notifyIconData{}
	nid.cbSize = uint32(unsafe.Sizeof(*nid))
	nid.hWnd = hwnd
	nid.uID = 1
	nid.uFlags = nifMessage | nifIcon | nifTip
	nid.uCallbackMessage = wmTrayMsg
	nid.hIcon = icon
	setTip(nid, tooltip)

	trayMu.Lock()
	trayNid = nid
	trayMu.Unlock()

	procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(nid)))

	var m msg
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if ret == 0 || int32(ret) == -1 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func setTip(nid *notifyIconData, tip string) {
	utip, _ := syscall.UTF16FromString(tip)
	copy(nid.szTip[:], utip)
}

func UpdateTooltip(tip string) {
	trayMu.Lock()
	nid := trayNid
	trayMu.Unlock()
	if nid == nil {
		return
	}
	setTip(nid, tip)
	nid.uFlags = nifTip
	procShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(nid)))
	nid.uFlags = nifMessage | nifIcon | nifTip
}

func StopTray() {
	trayMu.Lock()
	hwnd := trayHwnd
	trayHwnd = 0
	trayMu.Unlock()
	if hwnd != 0 {
		procPostMessage.Call(hwnd, wmTrayShutdown, 0, 0)
	}
}
