//go:build !windows

package app

import (
	"context"
	"net"
)

func dialMPVIPC(ctx context.Context, address string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", address)
}
