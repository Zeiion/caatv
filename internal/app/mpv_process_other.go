//go:build !windows

package app

import "os/exec"

func configureMPVProcess(cmd *exec.Cmd) {}
