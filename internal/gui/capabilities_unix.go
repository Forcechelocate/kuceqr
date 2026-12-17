// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package gui

import "runtime"

func platformCapabilities() Capabilities {
	return Capabilities{Recycle: runtime.GOOS == "linux" || runtime.GOOS == "darwin", ContextMenu: true}
}
