// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package hook

import "testing"

func TestOpenCodeBridge(t *testing.T) {
	if testing.Short() {
		t.Skip("requires a real Git repository or child process")
	}
	testPluginBridge(t, "opencode")
}
