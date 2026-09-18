package app

import (
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
)

func discoverURLs(addr string) []string {
	port := parsePort(addr)
	candidates := []string{}

	host := parseHost(addr)
	if host != "" && host != "0.0.0.0" && host != "::" {
		candidates = append(candidates, fmt.Sprintf("http://%s:%s", host, port))
	}

	interfaces, _ := net.Interfaces()
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, rawAddr := range addrs {
			var ip net.IP
			switch addr := rawAddr.(type) {
			case *net.IPNet:
				ip = addr.IP
			case *net.IPAddr:
				ip = addr.IP
			}
			if ip == nil {
				continue
			}
			ip = ip.To4()
			if ip == nil || ip.IsLoopback() {
				continue
			}
			candidates = append(candidates, fmt.Sprintf("http://%s:%s", ip.String(), port))
		}
	}

	candidates = append(candidates, fmt.Sprintf("http://127.0.0.1:%s", port))
	seen := map[string]struct{}{}
	out := []string{}
	for _, candidate := range candidates {
		if _, ok := seen[candidate]; ok {
			continue
		}
		seen[candidate] = struct{}{}
		out = append(out, candidate)
	}
	slices.SortStableFunc(out, func(a, b string) int {
		aPriority := hostURLPriority(a)
		bPriority := hostURLPriority(b)
		switch {
		case aPriority < bPriority:
			return -1
		case aPriority > bPriority:
			return 1
		case a < b:
			return -1
		case a > b:
			return 1
		default:
			return 0
		}
	})
	return out
}

func hostURLPriority(rawURL string) int {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return 80
	}
	host := parsed.Hostname()
	if strings.EqualFold(host, "localhost") {
		return 90
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return 30
	}
	if ip.IsLoopback() {
		return 90
	}
	ip4 := ip.To4()
	if ip4 == nil {
		if ip.IsPrivate() {
			return 5
		}
		return 20
	}
	switch {
	case ip4[0] == 192 && ip4[1] == 168:
		return 0
	case ip4[0] == 10:
		return 1
	case ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31:
		return 2
	case ip4[0] == 100 && ip4[1]&0xc0 == 64:
		return 50
	case ip4[0] == 169 && ip4[1] == 254:
		return 60
	default:
		return 20
	}
}

func parsePort(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return strings.TrimPrefix(addr, ":")
	}
	if host, port, err := net.SplitHostPort(addr); err == nil {
		_ = host
		return port
	}
	return "4545"
}

func parseHost(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return ""
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		return strings.Trim(host, "[]")
	}
	return host
}
