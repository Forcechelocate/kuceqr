// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package testenv

import (
	"os/exec"
	"syscall"
)

func quietChild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
