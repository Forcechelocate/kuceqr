// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package rmdir

import (
	"github.com/spf13/cobra"
	removecmd "github.com/woodfishhhh/obituary/internal/cli/remove"
)

func NewCmd() *cobra.Command {
	return removecmd.NewCmd(true)
}
