// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package hook

import "os/exec"

func lookupObitOnPATH() (string, error) {
	return exec.LookPath("obit")
}
