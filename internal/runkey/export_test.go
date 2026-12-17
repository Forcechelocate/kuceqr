// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build windows

package runkey

import "strings"

func RegistryForTest(root string) Registry {
	if !strings.HasPrefix(root, `Software\obituary-test-`) {
		panic("Run tests require a disposable registry root")
	}
	return native{root: root}
}
