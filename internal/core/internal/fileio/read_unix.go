// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build linux || darwin

package fileio

import "os"

func readShared(path string) ([]byte, error) { return os.ReadFile(path) }
