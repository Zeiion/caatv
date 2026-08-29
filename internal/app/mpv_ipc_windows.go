//go:build windows

package app

import (
	"context"
	"net"

	"github.com/Microsoft/go-winio"
)

func dialMPVIPC(ctx context.Context, address string) (net.Conn, error) {
	return winio.DialPipeContext(ctx, address)
}
