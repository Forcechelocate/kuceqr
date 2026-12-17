// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build linux || darwin

package update

import (
	"context"
	"os/exec"
)

func updateCommand(ctx context.Context, argv []string) (*exec.Cmd, error) {
	return exec.CommandContext(ctx, argv[0], argv[1:]...), nil
}
