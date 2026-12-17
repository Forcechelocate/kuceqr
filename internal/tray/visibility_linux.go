// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build linux && desktop

package tray

import (
	"context"
	"log"
)

// StatusNotifierItem has no portable hide/show operation; the config switch
// remains available for future hosts, while the desktop entry stays usable.
func followVisibility(_ context.Context, _ *log.Logger) {}
