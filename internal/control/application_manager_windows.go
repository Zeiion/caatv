//go:build windows

package control

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

var (
	procPostMessageW     = user32.NewProc("PostMessageW")
	procTerminateProcess = kernel32.NewProc("TerminateProcess")
)

const (
	wmClose          = 0x0010
	processTerminate = 0x0001
)

type applicationWindow struct {
	Handle uintptr
	Title  string
}

func (w *WindowsExecutor) RunningApplications(ctx context.Context) ([]RunningApplicationInfo, error) {
	windowsByProcess, err := visibleApplicationWindows(ctx)
	if err != nil {
		return nil, err
	}
	applications := make([]RunningApplicationInfo, 0, len(windowsByProcess))
	for processID, windows := range windowsByProcess {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := processName(processID)
		if name == "" || len(windows) == 0 {
			continue
		}
		titles := make([]string, 0, len(windows))
		seenTitles := map[string]struct{}{}
		for _, window := range windows {
			title := strings.TrimSpace(window.Title)
			if title == "" {
				continue
			}
			key := strings.ToLower(title)
			if _, exists := seenTitles[key]; exists {
				continue
			}
			seenTitles[key] = struct{}{}
			titles = append(titles, title)
		}
		if len(titles) == 0 {
			continue
		}
		reason := protectedApplicationReason(processID, name)
		applications = append(applications, RunningApplicationInfo{
			ProcessID:       processID,
			ProcessName:     name,
			Title:           titles[0],
			WindowTitles:    titles,
			WindowCount:     len(windows),
			Protected:       reason != "",
			ProtectedReason: reason,
		})
	}
	sort.SliceStable(applications, func(i, j int) bool {
		if applications[i].Protected != applications[j].Protected {
			return !applications[i].Protected
		}
		left := strings.ToLower(applicationSortValue(applications[i]))
		right := strings.ToLower(applicationSortValue(applications[j]))
		if left == right {
			return applications[i].ProcessID < applications[j].ProcessID
		}
		return left < right
	})
	if len(applications) > 64 {
		applications = applications[:64]
	}
	return applications, nil
}

func (w *WindowsExecutor) ControlApplication(ctx context.Context, processID uint32, expectedProcessName, action string) error {
	if processID == 0 {
		return errors.New("application process ID is required")
	}
	expectedProcessName = strings.TrimSpace(expectedProcessName)
	if expectedProcessName == "" {
		return errors.New("application process name is required")
	}
	windowsByProcess, err := visibleApplicationWindows(ctx)
	if err != nil {
		return err
	}
	windows := windowsByProcess[processID]
	if len(windows) == 0 {
		return errors.New("application is no longer running or has no visible window")
	}
	currentName := processName(processID)
	if currentName == "" || !strings.EqualFold(currentName, expectedProcessName) {
		return errors.New("application identity changed; refresh and try again")
	}
	if reason := protectedApplicationReason(processID, currentName); reason != "" {
		return fmt.Errorf("application is protected: %s", reason)
	}

	switch strings.ToLower(strings.TrimSpace(action)) {
	case "close":
		posted := 0
		for _, window := range windows {
			if err := ctx.Err(); err != nil {
				return err
			}
			result, _, callErr := procPostMessageW.Call(window.Handle, wmClose, 0, 0)
			if result != 0 {
				posted++
				continue
			}
			if callErr != syscall.Errno(0) && w.logger != nil {
				w.logger.Printf("post WM_CLOSE to %s (%d): %v", currentName, processID, callErr)
			}
		}
		if posted == 0 {
			return errors.New("application did not accept the close request")
		}
		return nil
	case "force_kill":
		handle, _, callErr := procOpenProcess.Call(processTerminate, 0, uintptr(processID))
		if handle == 0 {
			return fmt.Errorf("open application for termination: %w", callErr)
		}
		defer procCloseHandle.Call(handle)
		result, _, callErr := procTerminateProcess.Call(handle, 1)
		if result == 0 {
			return fmt.Errorf("terminate application: %w", callErr)
		}
		return nil
	default:
		return fmt.Errorf("unsupported application action: %s", action)
	}
}

func visibleApplicationWindows(ctx context.Context) (map[uint32][]applicationWindow, error) {
	result := map[uint32][]applicationWindow{}
	var callbackErr error
	callback := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		if ctx.Err() != nil {
			callbackErr = ctx.Err()
			return 0
		}
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		if visible == 0 {
			return 1
		}
		title := boundedApplicationTitle(windowTitle(hwnd))
		if title == "" {
			return 1
		}
		var processID uint32
		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&processID)))
		if processID == 0 {
			return 1
		}
		if len(result[processID]) >= 16 {
			return 1
		}
		result[processID] = append(result[processID], applicationWindow{Handle: hwnd, Title: title})
		return 1
	})
	enumerated, _, callErr := procEnumWindows.Call(callback, 0)
	if callbackErr != nil {
		return nil, callbackErr
	}
	if enumerated == 0 && callErr != syscall.Errno(0) {
		return nil, fmt.Errorf("enumerate application windows: %w", callErr)
	}
	return result, nil
}

func boundedApplicationTitle(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(value, "\r", " "), "\n", " "))
	runes := []rune(value)
	if len(runes) > 300 {
		value = string(runes[:300])
	}
	return value
}

func protectedApplicationReason(processID uint32, processNameValue string) string {
	if processID == uint32(os.Getpid()) {
		return "CAATV 服务正在提供遥控连接"
	}
	name := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(processNameValue), ".exe"))
	switch name {
	case "caatv-server", "caatv-desktop-shell":
		return "CAATV 自身组件"
	case "explorer":
		return "Windows 桌面与任务栏"
	case "system", "registry", "smss", "csrss", "wininit", "services", "lsass", "winlogon", "dwm", "fontdrvhost", "sihost",
		"textinputhost", "shellexperiencehost", "startmenuexperiencehost", "searchhost", "applicationframehost", "securityhealthsystray":
		return "Windows 系统关键进程"
	default:
		return ""
	}
}

func applicationSortValue(application RunningApplicationInfo) string {
	if processName := strings.TrimSpace(application.ProcessName); processName != "" {
		return processName
	}
	return application.Title
}
