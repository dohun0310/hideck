//go:build linux

package mms

import (
	"syscall"

	"golang.org/x/sys/unix"
)

// bindToDevice pins sockets to iface with SO_BINDTODEVICE so MMS traffic
// leaves through the modem even when the default route is the LAN.
func bindToDevice(iface string) func(network, address string, c syscall.RawConn) error {
	if iface == "" {
		return nil
	}
	return func(_, _ string, c syscall.RawConn) error {
		var sockErr error
		if err := c.Control(func(fd uintptr) {
			sockErr = unix.SetsockoptString(int(fd), unix.SOL_SOCKET, unix.SO_BINDTODEVICE, iface)
		}); err != nil {
			return err
		}
		return sockErr
	}
}
