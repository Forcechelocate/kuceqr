// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build windows

package containercli

import (
	"os/exec"
	"syscall"
)

// HideWindow prevents console window flashes when invoking CLI tools on Windows.
func HideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000, HideWindow: true}
}
