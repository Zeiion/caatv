//go:build !windows

package control

import "log"

func NewDefaultExecutor(logger *log.Logger) Executor {
	return NewNoopExecutor(logger)
}
