// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package containercli

import "os/exec"

// HideWindow is a no-op on non-Windows platforms.
func HideWindow(*exec.Cmd) {}
