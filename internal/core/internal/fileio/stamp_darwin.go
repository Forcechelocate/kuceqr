// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build darwin

package fileio

import "syscall"

func statChangeNano(st *syscall.Stat_t) int64 { return st.Ctimespec.Nano() }
