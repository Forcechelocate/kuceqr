// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build linux || darwin

package gitclean

import (
	"os/exec"
)

func hideWindow(cmd *exec.Cmd) {}
