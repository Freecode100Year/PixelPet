//go:build linux

package platform

/*
#cgo pkg-config: xscrnsaver x11
#include <X11/extensions/scrnsaver.h>
#include <X11/Xlib.h>
#include <stdlib.h>

static unsigned long getIdleMs() {
    Display *dpy = XOpenDisplay(NULL);
    if (!dpy) return 0;
    XScreenSaverInfo *info = XScreenSaverAllocInfo();
    if (!info) { XCloseDisplay(dpy); return 0; }
    XScreenSaverQueryInfo(dpy, DefaultRootWindow(dpy), info);
    unsigned long idle = info->idle;
    XFree(info);
    XCloseDisplay(dpy);
    return idle;
}
*/
import "C"

func IdleSeconds() float64 {
	return float64(C.getIdleMs()) / 1000.0
}

func SystemLanguage() string {
	return "en"
}

func IsFullscreen() bool {
	return false
}

func IsDesktopShowing() bool {
	return true
}
