//go:build windows

package control

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestProtectedApplicationReason(t *testing.T) {
	if reason := protectedApplicationReason(uint32(os.Getpid()), "test.exe"); reason == "" {
		t.Fatal("current CAATV process must be protected")
	}
	for _, process := range []string{"caatv-server.exe", "caatv-desktop-shell.exe", "explorer.exe", "winlogon.exe"} {
		if reason := protectedApplicationReason(42, process); reason == "" {
			t.Fatalf("expected %s to be protected", process)
		}
	}
	if reason := protectedApplicationReason(42, "notepad.exe"); reason != "" {
		t.Fatalf("ordinary application was protected: %s", reason)
	}
}

func TestBoundedApplicationTitle(t *testing.T) {
	value := boundedApplicationTitle("  line one\r\nline two  ")
	if value != "line one  line two" {
		t.Fatalf("title = %q", value)
	}
	long := strings.Repeat("界", 400)
	if got := []rune(boundedApplicationTitle(long)); len(got) != 300 {
		t.Fatalf("title length = %d", len(got))
	}
}

func TestApplicationSortValueStaysStableWhenWindowTitleChanges(t *testing.T) {
	first := RunningApplicationInfo{ProcessName: "chrome.exe", Title: "Episode 1 - Chrome"}
	second := RunningApplicationInfo{ProcessName: "chrome.exe", Title: "Episode 2 - Chrome"}
	if applicationSortValue(first) != applicationSortValue(second) {
		t.Fatalf("changing a window title must not reorder the application: %q != %q", applicationSortValue(first), applicationSortValue(second))
	}
	if got := applicationSortValue(RunningApplicationInfo{Title: "Untitled process"}); got != "Untitled process" {
		t.Fatalf("title fallback = %q", got)
	}
}

func TestRunningApplicationsLiveEnumeration(t *testing.T) {
	if os.Getenv("CAATV_APPLICATION_MANAGER_INTEGRATION") != "1" {
		t.Skip("set CAATV_APPLICATION_MANAGER_INTEGRATION=1 to enumerate visible Windows applications")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	applications, err := (&WindowsExecutor{}).RunningApplications(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, application := range applications {
		if application.ProcessID == 0 || application.ProcessName == "" || application.Title == "" || application.WindowCount == 0 {
			t.Fatalf("incomplete application: %#v", application)
		}
		t.Logf("application=%q process=%q pid=%d windows=%d protected=%t", application.Title, application.ProcessName, application.ProcessID, application.WindowCount, application.Protected)
		if application.Protected {
			if err := (&WindowsExecutor{}).ControlApplication(ctx, application.ProcessID, application.ProcessName, "close"); err == nil {
				t.Fatalf("protected application accepted a close request: %#v", application)
			}
		}
	}
}

func TestControlApplicationLiveCloseAndForce(t *testing.T) {
	if os.Getenv("CAATV_APPLICATION_MANAGER_CONTROL_INTEGRATION") != "1" {
		t.Skip("set CAATV_APPLICATION_MANAGER_CONTROL_INTEGRATION=1 to close isolated test windows")
	}
	executor := &WindowsExecutor{}
	for _, action := range []string{"close", "force_kill"} {
		t.Run(action, func(t *testing.T) {
			title := "CAATV Application Manager Test " + action
			process := startIsolatedApplicationWindow(t, title)
			processID := uint32(process.Process.Pid)
			waitForApplicationWindow(t, executor, processID, title)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if err := executor.ControlApplication(ctx, processID, "powershell.exe", action); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- process.Wait() }()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				_ = process.Process.Kill()
				t.Fatalf("isolated test application did not exit after %s", action)
			}
		})
	}
}

func startIsolatedApplicationWindow(t *testing.T, title string) *exec.Cmd {
	t.Helper()
	script := `$form = New-Object Windows.Forms.Form; ` +
		`$form.Text = $env:CAATV_APPLICATION_TEST_TITLE; ` +
		`$form.ShowInTaskbar = $false; ` +
		`$form.WindowState = [Windows.Forms.FormWindowState]::Minimized; ` +
		`[Windows.Forms.Application]::Run($form)`
	process := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-STA", "-Command", "Add-Type -AssemblyName System.Windows.Forms; "+script)
	process.Env = append(os.Environ(), "CAATV_APPLICATION_TEST_TITLE="+title)
	process.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if process.ProcessState == nil {
			_ = process.Process.Kill()
			_, _ = process.Process.Wait()
		}
	})
	return process
}

func waitForApplicationWindow(t *testing.T, executor *WindowsExecutor, processID uint32, title string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		applications, err := executor.RunningApplications(ctx)
		cancel()
		if err == nil {
			for _, application := range applications {
				if application.ProcessID == processID && strings.Contains(application.Title, title) {
					return
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("isolated application window %q did not appear", title)
}
