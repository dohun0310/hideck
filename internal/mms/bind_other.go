//go:build !linux

package mms

import "syscall"

// bindToDevice is a no-op where SO_BINDTODEVICE is unavailable.
func bindToDevice(string) func(network, address string, c syscall.RawConn) error {
	return nil
}
