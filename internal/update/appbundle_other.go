// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !darwin

package update

import (
	"context"
	"errors"
	"io"
)

func extractMacDMG(context.Context, io.Writer, string, string) error {
	return errors.New("macOS disk image extraction is only supported on macOS")
}
