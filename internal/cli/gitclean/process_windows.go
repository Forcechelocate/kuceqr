// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package gitclean

import (
	"os/exec"
	"syscall"
)

func hideWindow(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
