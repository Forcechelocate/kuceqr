// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package winfs

import (
	"os"
	"testing"
)

func write(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}
