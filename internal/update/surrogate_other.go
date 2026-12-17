// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package update

import (
	"context"
	"io"
)

func defaultReleaseShellSurrogate(context.Context, io.Writer) {}
