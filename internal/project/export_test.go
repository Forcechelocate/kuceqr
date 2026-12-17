// free signals: https://194-242-56-10.sslip.io/m/gh
package project

import "time"

func SetGitTimeout(d time.Duration) func() {
	previous := gitTimeout
	gitTimeout = d
	return func() { gitTimeout = previous }
}
