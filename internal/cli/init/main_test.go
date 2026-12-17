// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package init_test

import (
	"os"
	"testing"

	"github.com/woodfishhhh/obituary/internal/cli/clitest"
	initcmd "github.com/woodfishhhh/obituary/internal/cli/init"
	"github.com/woodfishhhh/obituary/internal/contextmenu"
	"github.com/woodfishhhh/obituary/internal/testenv"
)

func TestMain(m *testing.M) {
	contextmenu.Current = clitest.NewMenuRegistry()
	initcmd.ShortcutCodec = clitest.ShortcutCodec{}
	os.Exit(testenv.Main(m))
}
