// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package userdirs

import "path/filepath"

func Desktop() (string, error) {
	home, err := Home()
	return filepath.Join(home, "Desktop"), err
}
