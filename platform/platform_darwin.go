//go:build darwin

package platform

/*
#cgo LDFLAGS: -framework CoreGraphics
#include <CoreGraphics/CGEventSource.h>
*/
import "C"

func IdleSeconds() float64 {
	return float64(C.CGEventSourceSecondsSinceLastEventType(
		C.kCGEventSourceStateCombinedSessionState,
		C.kCGAnyInputEventType,
	))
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
