//go:build !windows

package platform

type TrayEvent int

const (
	TrayToggle TrayEvent = iota
	TrayQuit
)

func RunTray(tooltip string) <-chan TrayEvent {
	return make(chan TrayEvent)
}

func UpdateTooltip(tip string) {}

func StopTray() {}
