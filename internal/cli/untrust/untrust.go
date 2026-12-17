// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package untrust

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/woodfishhhh/obituary/internal/cli/cmdutil"
	rulescmd "github.com/woodfishhhh/obituary/internal/cli/rules"
)

func NewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "untrust [rules file]",
		Short: "Stop applying the project's .obitrules",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := rulescmd.RulesFile(args)
			if err != nil {
				return err
			}
			e, err := cmdutil.Engine()
			if err != nil {
				return err
			}
			was, err := e.Trust.Untrust(path)
			if err != nil {
				return err
			}
			if was {
				fmt.Println(cmdutil.Text("cli.untrust.no_longer_trusted"), path)
			} else {
				fmt.Println(cmdutil.Text("cli.untrust.was_not_trusted"), path)
			}
			return nil
		},
	}
}
