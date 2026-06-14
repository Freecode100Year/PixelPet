//go:build !windows && !darwin && !linux

package platform

func IdleSeconds() float64 {
	return 0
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
