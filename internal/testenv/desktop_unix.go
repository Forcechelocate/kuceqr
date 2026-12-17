// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package testenv

func realDesktopSnapshot() (desktopFootprint, error) { return desktopFootprint{}, nil }
func isolateRegistry() (func() error, error)         { return func() error { return nil }, nil }
