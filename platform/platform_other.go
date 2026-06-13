//go:build !windows && !darwin && !linux

package platform

func IdleSeconds() float64 {
	return 0
}

func IsFullscreen() bool {
	return false
}
