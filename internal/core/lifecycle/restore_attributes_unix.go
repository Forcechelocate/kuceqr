// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build linux || darwin

package lifecycle

import (
	"os"
	"syscall"
)

func isReparse(info os.FileInfo) bool { return info.Mode()&os.ModeSymlink != 0 }

const restoreLinkLoop = syscall.ELOOP
