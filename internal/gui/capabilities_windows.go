// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build windows

package gui

func platformCapabilities() Capabilities {
	return Capabilities{Recycle: true, TrayVisibility: true, ContextMenu: true, Taskbar: true, StartMenu: true, DesktopShortcut: true}
}
