//go:build windows

package app

import (
	"fmt"
	"net"
	"syscall"
)

// setSSDPMulticastOptions mirrors the Unix build using Windows socket handles.
// Standard library only, so the build needs no extra modules.
func setSSDPMulticastOptions(conn *net.UDPConn, _ *net.Interface, ttl int) error {
	if conn == nil {
		return fmt.Errorf("nil SSDP socket")
	}
	raw, err := conn.SyscallConn()
	if err != nil {
		return fmt.Errorf("ssdp socket access: %w", err)
	}
	var sockErr error
	controlErr := raw.Control(func(fd uintptr) {
		handle := syscall.Handle(fd)
		if ttl > 0 {
			if sockErr = syscall.SetsockoptInt(handle, syscall.IPPROTO_IP, syscall.IP_MULTICAST_TTL, ttl); sockErr != nil {
				return
			}
		}
		sockErr = syscall.SetsockoptInt(handle, syscall.IPPROTO_IP, syscall.IP_MULTICAST_LOOP, 1)
	})
	if controlErr != nil {
		return fmt.Errorf("ssdp socket control: %w", controlErr)
	}
	if sockErr != nil {
		return fmt.Errorf("set multicast options: %w", sockErr)
	}
	return nil
}
