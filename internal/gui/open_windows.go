// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build windows

package gui

import "path/filepath"

func companionExecutables(dir string) (string, string) {
	return filepath.Join(dir, "obit.exe"), filepath.Join(dir, "obitd.exe")
}
