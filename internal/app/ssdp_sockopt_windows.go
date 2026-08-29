//go:build windows

package app

import (
	"fmt"
	"net"
	"strings"
	"syscall"
)

const windowsIPUnicastIF = 31

// setSSDPMulticastOptions pins multicast and unicast replies to the listener's
// interface where Windows exposes the required socket options.
func setSSDPMulticastOptions(conn *net.UDPConn, iface *net.Interface, ttl int) error {
	if conn == nil {
		return fmt.Errorf("nil SSDP socket")
	}
	rawConn, err := conn.SyscallConn()
	if err != nil {
		return fmt.Errorf("ssdp socket access: %w", err)
	}
	errors := []string{}
	controlErr := rawConn.Control(func(fd uintptr) {
		handle := syscall.Handle(fd)
		if iface != nil {
			ip := ssdpInterfaceFirstIPv4(*iface)
			if ip == nil {
				errors = append(errors, "interface: no IPv4 address")
			} else {
				var addr [4]byte
				copy(addr[:], ip)
				if err := syscall.SetsockoptInet4Addr(handle, syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, addr); err != nil {
					errors = append(errors, "interface: "+err.Error())
				}
			}
			if iface.Index > 0 {
				index := windowsNetworkByteOrderInt(uint32(iface.Index))
				if err := syscall.SetsockoptInt(handle, syscall.IPPROTO_IP, windowsIPUnicastIF, index); err != nil {
					errors = append(errors, "unicast interface: "+err.Error())
				}
			}
		}
		if ttl > 0 {
			if err := syscall.SetsockoptInt(handle, syscall.IPPROTO_IP, syscall.IP_MULTICAST_TTL, ttl); err != nil {
				errors = append(errors, "ttl: "+err.Error())
			}
		}
		if err := syscall.SetsockoptInt(handle, syscall.IPPROTO_IP, syscall.IP_MULTICAST_LOOP, 1); err != nil {
			errors = append(errors, "loopback: "+err.Error())
		}
	})
	if controlErr != nil {
		errors = append(errors, "control: "+controlErr.Error())
	}
	if len(errors) > 0 {
		return fmt.Errorf("%s", strings.Join(errors, "; "))
	}
	return nil
}

func windowsNetworkByteOrderInt(value uint32) int {
	return int((value&0x000000ff)<<24 | (value&0x0000ff00)<<8 | (value&0x00ff0000)>>8 | (value&0xff000000)>>24)
}

func ssdpInterfaceFirstIPv4(iface net.Interface) net.IP {
	for _, ip := range ssdpInterfaceIPv4s(iface) {
		if ip4 := ip.To4(); ip4 != nil {
			return ip4
		}
	}
	return nil
}
