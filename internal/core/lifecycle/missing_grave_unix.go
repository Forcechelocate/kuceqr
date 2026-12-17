// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package lifecycle

import (
	"errors"
	"os"

	corefs "github.com/woodfishhhh/obituary/internal/core/fs"
)

func isMissingPathError(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, corefs.ErrNotFound)
}
