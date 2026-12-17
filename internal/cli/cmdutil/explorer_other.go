// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package cmdutil

// SkipExplorerCheck: Cobra's double-click check exists only on Windows.
func SkipExplorerCheck() {}
