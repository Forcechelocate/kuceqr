// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build linux || darwin

package gui

import (
	"os"
)

func openLog(path string) (*os.File, error) { return os.Open(path) }
