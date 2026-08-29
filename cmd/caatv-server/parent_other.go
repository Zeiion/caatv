//go:build !windows

package main

import (
	"context"
	"log"
	"os"
	"syscall"
	"time"
)

func watchParentProcess(ctx context.Context, pid int, logger *log.Logger, cancel context.CancelFunc) {
	process, err := os.FindProcess(pid)
	if err != nil {
		logger.Printf("parent-pid=%d watch unavailable: %v", pid, err)
		return
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		if err := process.Signal(syscall.Signal(0)); err != nil {
			logger.Printf("parent-pid=%d exited; shutting down", pid)
			cancel()
			return
		}
	}
}
