//go:build windows

package instance

// setTestUmask does nothing, as there is no umask
func setTestUmask(int) func() { return func() {} }
