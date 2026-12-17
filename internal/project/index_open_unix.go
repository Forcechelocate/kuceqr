// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build linux || darwin

package project

import (
	"os"
)

func openIndex(path string) (*os.File, error) { return os.Open(path) }
