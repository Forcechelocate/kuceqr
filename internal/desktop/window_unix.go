// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package desktop

import "fmt"

const WindowClass = "ObituaryManagementWindow"

func SetTaskbar(bool) error { return fmt.Errorf("taskbar visibility is Windows-only") }
