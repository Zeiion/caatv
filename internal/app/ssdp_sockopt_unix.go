//go:build !windows

package app

import (
	"fmt"
	"net"
	"syscall"
)

// setSSDPMulticastOptions pins the outbound multicast TTL on the SSDP socket and
// enables loopback so several CAATV roles on one host still discover each other.
// It uses only the standard library so the build stays dependency-free (no
// module downloads needed). Per-interface listeners are already bound
// separately, so outbound interface selection is left to the OS.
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
		if ttl > 0 {
			if sockErr = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_TTL, ttl); sockErr != nil {
				return
			}
		}
		sockErr = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_LOOP, 1)
	})
	if controlErr != nil {
		return fmt.Errorf("ssdp socket control: %w", controlErr)
	}
	if sockErr != nil {
		return fmt.Errorf("set multicast options: %w", sockErr)
	}
	return nil
}
