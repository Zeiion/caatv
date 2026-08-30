//go:build windows

package control

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// CurrentCastExternalInputBinding returns the exact process/window identity
// that the page-cast input guard will accept. It performs no input injection.
func (w *WindowsExecutor) CurrentCastExternalInputBinding(ctx context.Context) (CastExternalInputBinding, error) {
	if err := ctx.Err(); err != nil {
		return CastExternalInputBinding{}, err
	}
	w.castPageInputMu.Lock()
	defer w.castPageInputMu.Unlock()

	hwnd, pid, created, required, err := w.resolveCastPageInputWindow(ctx)
	if err != nil {
		return CastExternalInputBinding{}, err
	}
	if !required {
		return CastExternalInputBinding{}, errors.New("网页投屏输入保护未激活")
	}
	if err := w.focusCastPageInputWindow(ctx, hwnd, pid, created); err != nil {
		return CastExternalInputBinding{}, err
	}
	if err := w.verifyCastPageInputWindow(hwnd, pid, created); err != nil {
		return CastExternalInputBinding{}, err
	}
	rect, err := windowRect(hwnd)
	if err != nil {
		return CastExternalInputBinding{}, fmt.Errorf("读取网页投屏窗口边界：%w", err)
	}
	executablePath, err := processImagePathForCreation(pid, created)
	if err != nil {
		return CastExternalInputBinding{}, fmt.Errorf("读取网页投屏浏览器路径：%w", err)
	}
	if err := w.verifyCastPageInputWindow(hwnd, pid, created); err != nil {
		return CastExternalInputBinding{}, err
	}

	return CastExternalInputBinding{
		ProfilePath:            filepath.Clean(filepath.Join(os.TempDir(), "caatv-cast-page")),
		ExecutablePath:         filepath.Clean(executablePath),
		ProcessID:              pid,
		ProcessCreatedFileTime: created,
		WindowHandle:           uint64(hwnd),
		WindowX:                int(rect.Left),
		WindowY:                int(rect.Top),
		WindowWidth:            int(rect.Right - rect.Left),
		WindowHeight:           int(rect.Bottom - rect.Top),
	}, nil
}

// processImagePathForCreation binds the path query and creation-token check to
// one native process handle, so PID reuse cannot splice evidence from two
// different processes.
func processImagePathForCreation(pid uint32, expectedCreated uint64) (string, error) {
	if pid == 0 || expectedCreated == 0 {
		return "", errors.New("进程身份不完整")
	}
	handle, _, callErr := procOpenProcess.Call(
		uintptr(processQueryLimitedInformation),
		0,
		uintptr(pid),
	)
	if handle == 0 {
		return "", fmt.Errorf("open process %d: %w", pid, callErr)
	}
	defer procCloseHandle.Call(handle)

	var created syscall.Filetime
	var exited syscall.Filetime
	var kernel syscall.Filetime
	var user syscall.Filetime
	result, _, callErr := procGetProcessTimes.Call(
		handle,
		uintptr(unsafe.Pointer(&created)),
		uintptr(unsafe.Pointer(&exited)),
		uintptr(unsafe.Pointer(&kernel)),
		uintptr(unsafe.Pointer(&user)),
	)
	if result == 0 {
		return "", fmt.Errorf("read process %d creation time: %w", pid, callErr)
	}
	actualCreated := uint64(created.HighDateTime)<<32 | uint64(created.LowDateTime)
	if actualCreated != expectedCreated {
		return "", fmt.Errorf("进程创建标识已变化（期望 %d，实际 %d）", expectedCreated, actualCreated)
	}

	buffer := make([]uint16, 32768)
	size := uint32(len(buffer))
	result, _, callErr = procQueryFullProcess.Call(
		handle,
		0,
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if result == 0 || size == 0 {
		return "", fmt.Errorf("query process %d image path: %w", pid, callErr)
	}
	return syscall.UTF16ToString(buffer[:size]), nil
}
