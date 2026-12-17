// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build linux || darwin

package e2e_test

import (
	"os"
	"testing"

	"github.com/woodfishhhh/obituary/internal/testenv"
)

func TestMain(m *testing.M) { os.Exit(testenv.Main(m)) }
