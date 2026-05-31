package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"caatv/internal/store"
)

const defaultWakeBroadcast = "255.255.255.255"

var sendWakePacketFunc = sendWakePacket

func sanitizeWakeTarget(req wakeRequest) (store.WakeTarget, error) {
	mac, err := parseWakeMAC(req.MAC)
	if err != nil {
		return store.WakeTarget{}, err
	}

	broadcast := strings.TrimSpace(req.Broadcast)
	port := req.Port
	if host, portText, err := net.SplitHostPort(broadcast); err == nil {
		broadcast = host
		if port == 0 {
			parsedPort, parseErr := strconv.Atoi(portText)
			if parseErr != nil {
				return store.WakeTarget{}, errors.New("唤醒端口无效")
			}
			port = parsedPort
		}
	}
	if broadcast == "" {
		broadcast = defaultWakeBroadcast
	}
	ip := net.ParseIP(broadcast)
	if ip == nil {
		return store.WakeTarget{}, errors.New("广播地址必须是有效 IP")
	}
	if port == 0 {
		port = 9
	}
	if port < 1 || port > 65535 {
		return store.WakeTarget{}, errors.New("唤醒端口必须在 1 到 65535 之间")
	}

	name := trimRunes(req.Name, 36)
	if name == "" {
		name = "Wake " + mac.String()
	}
	return store.WakeTarget{
		ID:        sanitizeID(req.TargetID),
		Name:      name,
		MAC:       normalizeWakeMAC(mac),
		Broadcast: ip.String(),
		Port:      port,
	}, nil
}

func parseWakeMAC(value string) (net.HardwareAddr, error) {
	mac, err := net.ParseMAC(strings.TrimSpace(value))
	if err != nil || len(mac) != 6 {
		return nil, errors.New("MAC 地址格式无效")
	}
	return mac, nil
}

func normalizeWakeMAC(mac net.HardwareAddr) string {
	return strings.ToUpper(mac.String())
}

func sendWakePacket(ctx context.Context, target store.WakeTarget) error {
	packet, err := buildWakeMagicPacket(target.MAC)
	if err != nil {
		return err
	}
	broadcast := strings.TrimSpace(target.Broadcast)
	if broadcast == "" {
		broadcast = defaultWakeBroadcast
	}
	ip := net.ParseIP(broadcast)
	if ip == nil {
		return errors.New("广播地址必须是有效 IP")
	}
	port := target.Port
	if port == 0 {
		port = 9
	}

	conn, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return fmt.Errorf("打开 UDP 端口失败：%w", err)
	}
	defer conn.Close()

	deadline := time.Now().Add(1500 * time.Millisecond)
	if value, ok := ctx.Deadline(); ok && value.Before(deadline) {
		deadline = value
	}
	_ = conn.SetWriteDeadline(deadline)
	_, err = conn.WriteTo(packet, &net.UDPAddr{IP: ip, Port: port})
	if err != nil {
		return fmt.Errorf("发送 Magic Packet 失败：%w", err)
	}
	return nil
}

func buildWakeMagicPacket(macText string) ([]byte, error) {
	mac, err := parseWakeMAC(macText)
	if err != nil {
		return nil, err
	}
	packet := make([]byte, 6+16*len(mac))
	for i := 0; i < 6; i++ {
		packet[i] = 0xff
	}
	offset := 6
	for i := 0; i < 16; i++ {
		copy(packet[offset:offset+len(mac)], mac)
		offset += len(mac)
	}
	return packet, nil
}

func listWakeAdapters() []WakeAdapter {
	interfaces, err := net.Interfaces()
	if err != nil {
		return []WakeAdapter{}
	}
	adapters := []WakeAdapter{}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || len(iface.HardwareAddr) != 6 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, rawAddr := range addrs {
			ipNet, ok := rawAddr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil || ip.IsLoopback() {
				continue
			}
			adapters = append(adapters, WakeAdapter{
				Name:      iface.Name,
				MAC:       normalizeWakeMAC(iface.HardwareAddr),
				Address:   ip.String(),
				Broadcast: ipv4Broadcast(ip, ipNet.Mask),
			})
		}
	}
	slices.SortFunc(adapters, func(a, b WakeAdapter) int {
		if a.Name == b.Name {
			return strings.Compare(a.Address, b.Address)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return adapters
}

func ipv4Broadcast(ip net.IP, mask net.IPMask) string {
	ip4 := ip.To4()
	if ip4 == nil || len(mask) != net.IPv4len {
		return defaultWakeBroadcast
	}
	out := make(net.IP, net.IPv4len)
	for i := range out {
		out[i] = ip4[i] | ^mask[i]
	}
	return out.String()
}
