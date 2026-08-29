//go:build windows

package main

import (
	"context"
	"log"
	"syscall"
	"time"
)

const (
	processSynchronize = 0x00100000
	waitTimeout        = 0x00000102
	waitFailed         = 0xffffffff
)

func watchParentProcess(ctx context.Context, pid int, logger *log.Logger, cancel context.CancelFunc) {
	handle, err := syscall.OpenProcess(processSynchronize, false, uint32(pid))
	if err != nil {
		logger.Printf("parent-pid=%d watch unavailable: %v", pid, err)
		return
	}
	defer syscall.CloseHandle(handle)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		result, err := syscall.WaitForSingleObject(handle, 0)
		if err != nil || result == waitFailed {
			logger.Printf("parent-pid=%d watch failed: %v", pid, err)
			cancel()
			return
		}
		if result != waitTimeout {
			logger.Printf("parent-pid=%d exited; shutting down", pid)
			cancel()
			return
		}
	}
}
