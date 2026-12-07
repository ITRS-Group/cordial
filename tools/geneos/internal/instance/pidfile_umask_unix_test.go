//go:build !windows

package instance

import "syscall"

// setTestUmask sets the umask and returns a function to restore it
func setTestUmask(mask int) func() {
	previous := syscall.Umask(mask)
	return func() { syscall.Umask(previous) }
}
