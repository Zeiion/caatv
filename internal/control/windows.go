//go:build windows

package control

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"caatv/internal/store"
)

type WindowsExecutor struct {
	logger *log.Logger
}

type point struct {
	X int32
	Y int32
}

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	procGetCursor           = user32.NewProc("GetCursorPos")
	procSetCursor           = user32.NewProc("SetCursorPos")
	procMouseEvent          = user32.NewProc("mouse_event")
	procSendMessage         = user32.NewProc("SendMessageW")
	procKeybdEvent          = user32.NewProc("keybd_event")
	procGetWindowTextLength = user32.NewProc("GetWindowTextLengthW")
	procGetWindowText       = user32.NewProc("GetWindowTextW")
	procGetClassName        = user32.NewProc("GetClassNameW")
	procGetWindowThreadPID  = user32.NewProc("GetWindowThreadProcessId")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procEnumDisplayDevices  = user32.NewProc("EnumDisplayDevicesW")
	procEnumDisplaySettings = user32.NewProc("EnumDisplaySettingsW")
	procEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procMoveWindow          = user32.NewProc("MoveWindow")
	procShowWindow          = user32.NewProc("ShowWindow")
	procSetProcessDPI       = user32.NewProc("SetProcessDpiAwarenessContext")
	dxva2                   = syscall.NewLazyDLL("dxva2.dll")
	procPhysicalCount       = dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	procPhysicalMonitors    = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	procDestroyMonitors     = dxva2.NewProc("DestroyPhysicalMonitors")
	procSetVCPFeature       = dxva2.NewProc("SetVCPFeature")
	procGetVCPFeature       = dxva2.NewProc("GetVCPFeatureAndVCPFeatureReply")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcess         = kernel32.NewProc("OpenProcess")
	procCloseHandle         = kernel32.NewProc("CloseHandle")
	procQueryFullProcess    = kernel32.NewProc("QueryFullProcessImageNameW")
	errUnsupported          = fmt.Errorf("unsupported key")
)

const (
	mouseEventLeftDown  = 0x0002
	mouseEventLeftUp    = 0x0004
	mouseEventRightDown = 0x0008
	mouseEventRightUp   = 0x0010
	mouseEventWheel     = 0x0800

	keyEventFKeyUp = 0x0002

	hwndBroadcast  = 0xffff
	wmSysCommand   = 0x0112
	scMonitorPower = 0xF170

	displayDeviceAttachedToDesktop = 0x00000001
	displayDevicePrimaryDevice     = 0x00000004
	enumCurrentSettings            = 0xffffffff

	showWindowRestore  = 9
	showWindowMaximize = 3

	processQueryLimitedInformation = 0x1000

	vcpCodeBrightness  = 0x10
	vcpCodeContrast    = 0x12
	vcpCodeInputSource = 0x60
	vcpCodeVolume      = 0x62
	vcpCodePowerMode   = 0xD6
	vcpPowerOn         = 0x01
	vcpPowerOff        = 0x04
)

type displayDevice struct {
	Cb           uint32
	DeviceName   [32]uint16
	DeviceString [128]uint16
	StateFlags   uint32
	DeviceID     [128]uint16
	DeviceKey    [128]uint16
}

type devMode struct {
	DeviceName         [32]uint16
	SpecVersion        uint16
	DriverVersion      uint16
	Size               uint16
	DriverExtra        uint16
	Fields             uint32
	PositionX          int32
	PositionY          int32
	DisplayOrientation uint32
	DisplayFixedOutput uint32
	Color              int16
	Duplex             int16
	YResolution        int16
	TTOption           int16
	Collate            int16
	FormName           [32]uint16
	LogPixels          uint16
	BitsPerPel         uint32
	PelsWidth          uint32
	PelsHeight         uint32
	DisplayFlags       uint32
	DisplayFrequency   uint32
	ICMMethod          uint32
	ICMIntent          uint32
	MediaType          uint32
	DitherType         uint32
	Reserved1          uint32
	Reserved2          uint32
	PanningWidth       uint32
	PanningHeight      uint32
}

type monitorRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type monitorInfoEx struct {
	CbSize  uint32
	Monitor monitorRect
	Work    monitorRect
	Flags   uint32
	Device  [32]uint16
}

type physicalMonitor struct {
	Handle      uintptr
	Description [128]uint16
}

func NewWindowsExecutor(logger *log.Logger) *WindowsExecutor {
	if err := procSetProcessDPI.Find(); err == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4) keeps display bounds,
		// negative coordinates and HWND movement in the same physical-pixel space.
		if result, _, _ := procSetProcessDPI.Call(^uintptr(3)); result == 0 && logger != nil {
			logger.Printf("could not enable per-monitor V2 DPI awareness; Windows cast presentation will verify bounds before reporting success")
		}
	}
	return &WindowsExecutor{logger: logger}
}

func (w *WindowsExecutor) Name() string {
	return "windows"
}

func (w *WindowsExecutor) Displays(_ context.Context) ([]DisplayInfo, error) {
	displays := []DisplayInfo{}
	for adapterIndex := uint32(0); ; adapterIndex++ {
		var adapter displayDevice
		adapter.Cb = uint32(unsafe.Sizeof(adapter))
		result, _, _ := procEnumDisplayDevices.Call(0, uintptr(adapterIndex), uintptr(unsafe.Pointer(&adapter)), 0)
		if result == 0 {
			break
		}
		if adapter.StateFlags&displayDeviceAttachedToDesktop == 0 {
			continue
		}

		deviceName := utf16String(adapter.DeviceName[:])
		if deviceName == "" {
			continue
		}

		display := DisplayInfo{
			ID:         fmt.Sprintf("display-%d", len(displays)+1),
			Index:      len(displays) + 1,
			DeviceName: deviceName,
			Adapter:    utf16String(adapter.DeviceString[:]),
			Primary:    adapter.StateFlags&displayDevicePrimaryDevice != 0,
		}

		var monitor displayDevice
		monitor.Cb = uint32(unsafe.Sizeof(monitor))
		deviceNamePtr, err := syscall.UTF16PtrFromString(deviceName)
		if err == nil {
			monitorResult, _, _ := procEnumDisplayDevices.Call(
				uintptr(unsafe.Pointer(deviceNamePtr)),
				0,
				uintptr(unsafe.Pointer(&monitor)),
				0,
			)
			if monitorResult != 0 {
				display.Name = utf16String(monitor.DeviceString[:])
				display.MonitorID = utf16String(monitor.DeviceID[:])
			}
		}
		if display.Name == "" {
			display.Name = display.Adapter
		}
		if display.Name == "" {
			display.Name = fmt.Sprintf("显示器 %d", display.Index)
		}

		var mode devMode
		mode.Size = uint16(unsafe.Sizeof(mode))
		if deviceNamePtr != nil {
			settingsResult, _, _ := procEnumDisplaySettings.Call(
				uintptr(unsafe.Pointer(deviceNamePtr)),
				uintptr(enumCurrentSettings),
				uintptr(unsafe.Pointer(&mode)),
			)
			if settingsResult != 0 {
				display.X = int(mode.PositionX)
				display.Y = int(mode.PositionY)
				display.Width = int(mode.PelsWidth)
				display.Height = int(mode.PelsHeight)
			}
		}

		displays = append(displays, display)
	}
	if len(displays) == 0 {
		return nil, fmt.Errorf("no active display found")
	}
	return displays, nil
}

func (w *WindowsExecutor) ScreenPreview(ctx context.Context, displayID string) (ScreenPreview, error) {
	display, err := w.displayForPreview(ctx, displayID)
	if err != nil {
		return ScreenPreview{}, err
	}
	width := maxInt(display.Width, 640)
	height := maxInt(display.Height, 360)
	tmp, err := os.CreateTemp("", "caatv-preview-*.jpg")
	if err != nil {
		return ScreenPreview{}, fmt.Errorf("create preview file: %w", err)
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(tmpPath)

	script := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms; Add-Type -AssemblyName System.Drawing; $bounds = New-Object Drawing.Rectangle(%d, %d, %d, %d); $bmp = New-Object Drawing.Bitmap($bounds.Width, $bounds.Height); $g = [Drawing.Graphics]::FromImage($bmp); $g.CopyFromScreen($bounds.Location, [Drawing.Point]::Empty, $bounds.Size); $bmp.Save('%s', [Drawing.Imaging.ImageFormat]::Jpeg); $g.Dispose(); $bmp.Dispose();`,
		display.X, display.Y, width, height, escapePowerShellSingle(tmpPath))
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	if output, err := cmd.CombinedOutput(); err != nil {
		return ScreenPreview{}, fmt.Errorf("capture preview: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	bytes, err := os.ReadFile(tmpPath)
	if err != nil {
		return ScreenPreview{}, fmt.Errorf("read preview: %w", err)
	}
	if len(bytes) == 0 {
		return ScreenPreview{}, fmt.Errorf("preview image is empty")
	}
	return ScreenPreview{ContentType: "image/jpeg", Data: bytes}, nil
}

func (w *WindowsExecutor) ForegroundWindow(ctx context.Context) (ForegroundWindowInfo, error) {
	if err := ctx.Err(); err != nil {
		return ForegroundWindowInfo{}, err
	}
	hwnd, _, callErr := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return ForegroundWindowInfo{}, fmt.Errorf("get foreground window: %w", callErr)
	}

	info := ForegroundWindowInfo{
		Title:     windowTitle(hwnd),
		ClassName: windowClassName(hwnd),
	}

	var pid uint32
	procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	info.PID = pid
	info.Process = processName(pid)
	if rect, err := windowRect(hwnd); err == nil {
		info.X = int(rect.Left)
		info.Y = int(rect.Top)
		info.Width = maxInt(0, int(rect.Right-rect.Left))
		info.Height = maxInt(0, int(rect.Bottom-rect.Top))
		if display, ok := w.displayContainingRect(ctx, rect); ok {
			info.DisplayID = display.ID
			info.DisplayIndex = display.Index
			info.DisplayName = display.Name
		}
	}
	return info, nil
}

func (w *WindowsExecutor) MovePointer(_ context.Context, dx, dy float64) error {
	pos, err := currentPointer()
	if err != nil {
		return err
	}

	x := int32(math.Round(float64(pos.X) + dx))
	y := int32(math.Round(float64(pos.Y) + dy))

	result, _, callErr := procSetCursor.Call(uintptr(x), uintptr(y))
	if result == 0 {
		return fmt.Errorf("set cursor: %w", callErr)
	}
	return nil
}

func (w *WindowsExecutor) Click(ctx context.Context, button string, double bool) error {
	downFlag, upFlag, err := mouseFlags(button)
	if err != nil {
		return err
	}
	clicks := 1
	if double {
		clicks = 2
	}
	for idx := 0; idx < clicks; idx++ {
		if err := w.fireMouse(ctx, downFlag); err != nil {
			return err
		}
		if err := w.fireMouse(ctx, upFlag); err != nil {
			return err
		}
		if double && idx == 0 {
			time.Sleep(70 * time.Millisecond)
		}
	}
	return nil
}

func (w *WindowsExecutor) ButtonDown(ctx context.Context, button string) error {
	downFlag, _, err := mouseFlags(button)
	if err != nil {
		return err
	}
	return w.fireMouse(ctx, downFlag)
}

func (w *WindowsExecutor) ButtonUp(ctx context.Context, button string) error {
	_, upFlag, err := mouseFlags(button)
	if err != nil {
		return err
	}
	return w.fireMouse(ctx, upFlag)
}

func (w *WindowsExecutor) Scroll(_ context.Context, delta int) error {
	_, _, err := procMouseEvent.Call(
		uintptr(mouseEventWheel),
		0,
		0,
		uintptr(uint32(int32(delta))),
		0,
	)
	if err != syscall.Errno(0) {
		return fmt.Errorf("mouse wheel: %w", err)
	}
	return nil
}

func (w *WindowsExecutor) KeyTap(_ context.Context, key string, modifiers []string) error {
	mainKey, err := keyCode(key)
	if err != nil {
		return err
	}

	modifierCodes := make([]byte, 0, len(modifiers))
	for _, modifier := range modifiers {
		code, ok := modifierCode(modifier)
		if !ok {
			return fmt.Errorf("unsupported modifier: %s", modifier)
		}
		modifierCodes = append(modifierCodes, code)
	}

	for _, modifier := range modifierCodes {
		keyDown(modifier)
	}
	keyDown(mainKey)
	keyUp(mainKey)
	for idx := len(modifierCodes) - 1; idx >= 0; idx-- {
		keyUp(modifierCodes[idx])
	}
	return nil
}

func (w *WindowsExecutor) SendText(ctx context.Context, text string) error {
	script := fmt.Sprintf(
		`Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.SendKeys]::SendWait('%s')`,
		escapeSendKeys(text),
	)
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("send text: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (w *WindowsExecutor) MediaCommand(ctx context.Context, action string) error {
	key, ok := map[string]byte{
		"volume_up":   0xAF,
		"volume_down": 0xAE,
		"mute":        0xAD,
		"play_pause":  0xB3,
		"next":        0xB0,
		"previous":    0xB1,
	}[action]
	if !ok {
		return fmt.Errorf("unsupported media action: %s", action)
	}
	_ = ctx
	tapVirtualKey(key)
	return nil
}

func (w *WindowsExecutor) SystemCommand(ctx context.Context, action string) error {
	if strings.HasPrefix(action, "shutdown_schedule_") || strings.HasPrefix(action, "restart_schedule_") {
		prefix := "shutdown_schedule_"
		mode := "/s"
		if strings.HasPrefix(action, "restart_schedule_") {
			prefix = "restart_schedule_"
			mode = "/r"
		}
		seconds, err := strconv.Atoi(strings.TrimPrefix(action, prefix))
		if err != nil || seconds <= 0 {
			return fmt.Errorf("invalid power schedule: %s", action)
		}
		_ = exec.CommandContext(ctx, "shutdown.exe", "/a").Run()
		cmd := exec.CommandContext(ctx, "shutdown.exe", mode, "/t", strconv.Itoa(seconds))
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("schedule power action: %w (%s)", err, strings.TrimSpace(string(output)))
		}
		return nil
	}

	if strings.HasPrefix(action, "brightness_set_") {
		level, err := strconv.Atoi(strings.TrimPrefix(action, "brightness_set_"))
		if err != nil {
			return fmt.Errorf("invalid brightness action: %s", action)
		}
		return w.setBrightness(ctx, level)
	}
	if strings.HasPrefix(action, "display_brightness_") {
		level, target, ok := parseDisplayLevelAction(strings.TrimPrefix(action, "display_brightness_"))
		if !ok {
			return fmt.Errorf("invalid display brightness action: %s", action)
		}
		return w.setDisplayDDCBrightness(ctx, target, level)
	}
	if strings.HasPrefix(action, "display_contrast_") {
		level, target, ok := parseDisplayLevelAction(strings.TrimPrefix(action, "display_contrast_"))
		if !ok {
			return fmt.Errorf("invalid display contrast action: %s", action)
		}
		return w.setDisplayDDCContrast(ctx, target, level)
	}
	if strings.HasPrefix(action, "display_volume_") {
		level, target, ok := parseDisplayLevelAction(strings.TrimPrefix(action, "display_volume_"))
		if !ok {
			return fmt.Errorf("invalid display volume action: %s", action)
		}
		return w.setDisplayDDCVolume(ctx, target, level)
	}
	if strings.HasPrefix(action, "display_input_") {
		source, target, ok := parseDisplayInputAction(strings.TrimPrefix(action, "display_input_"))
		if !ok {
			return fmt.Errorf("invalid display input action: %s", action)
		}
		return w.setDisplayDDCInput(ctx, target, source)
	}
	if strings.HasPrefix(action, "display_vcp_") {
		code, value, target, ok := parseDisplayVCPAction(strings.TrimPrefix(action, "display_vcp_"))
		if !ok {
			return fmt.Errorf("invalid display VCP action: %s", action)
		}
		return w.setDisplayDDCVCP(ctx, target, code, value)
	}

	if action == "display_identify_all" {
		return w.identifyAllDisplays(ctx)
	}
	if strings.HasPrefix(action, "display_identify_") {
		return w.identifyDisplay(ctx, strings.TrimPrefix(action, "display_identify_"))
	}
	if strings.HasPrefix(action, "window_move_display_") {
		return w.moveForegroundWindowToDisplay(ctx, strings.TrimPrefix(action, "window_move_display_"))
	}
	if strings.HasPrefix(action, "display_power_off_") {
		return w.setDisplayDDCPower(ctx, strings.TrimPrefix(action, "display_power_off_"), vcpPowerOff)
	}
	if strings.HasPrefix(action, "display_power_on_") {
		return w.setDisplayDDCPower(ctx, strings.TrimPrefix(action, "display_power_on_"), vcpPowerOn)
	}
	if strings.HasPrefix(action, "display_sleep_") {
		return w.setDisplayDDCPower(ctx, strings.TrimPrefix(action, "display_sleep_"), vcpPowerOff)
	}
	if strings.HasPrefix(action, "display_wake_") {
		return w.setDisplayDDCPower(ctx, strings.TrimPrefix(action, "display_wake_"), vcpPowerOn)
	}

	var cmd *exec.Cmd
	switch action {
	case "lock":
		cmd = exec.CommandContext(ctx, "rundll32.exe", "user32.dll,LockWorkStation")
	case "sleep":
		cmd = exec.CommandContext(ctx, "rundll32.exe", "powrprof.dll,SetSuspendState", "0,1,0")
	case "restart":
		cmd = exec.CommandContext(ctx, "shutdown.exe", "/r", "/t", "0")
	case "shutdown":
		cmd = exec.CommandContext(ctx, "shutdown.exe", "/s", "/t", "0")
	case "shutdown_cancel":
		cmd = exec.CommandContext(ctx, "shutdown.exe", "/a")
		if output, err := cmd.CombinedOutput(); err != nil {
			if isShutdownCancelNoop(err, string(output)) {
				return nil
			}
			return fmt.Errorf("system action: %w (%s)", err, strings.TrimSpace(string(output)))
		}
		return nil
	case "display_off":
		return w.setDisplayPower(2)
	case "display_on":
		return w.wakeDisplay()
	case "display_settings":
		cmd = exec.CommandContext(ctx, "explorer.exe", "ms-settings:display")
	case "display_mode_extend":
		cmd = exec.CommandContext(ctx, "DisplaySwitch.exe", "/extend")
	case "display_mode_clone":
		cmd = exec.CommandContext(ctx, "DisplaySwitch.exe", "/clone")
	case "display_mode_internal":
		cmd = exec.CommandContext(ctx, "DisplaySwitch.exe", "/internal")
	case "display_mode_external":
		cmd = exec.CommandContext(ctx, "DisplaySwitch.exe", "/external")
	case "window_maximize":
		return w.maximizeForegroundWindow(ctx)
	default:
		return fmt.Errorf("unsupported system action: %s", action)
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("system action: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func isShutdownCancelNoop(err error, output string) bool {
	if exitErr, ok := err.(*exec.ExitError); ok {
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.ExitStatus() == 1116 {
			return true
		}
	}
	text := strings.ToLower(strings.TrimSpace(output))
	return strings.Contains(text, "no shutdown") ||
		strings.Contains(text, "shutdown was in progress") ||
		strings.Contains(text, "没有正在进行") ||
		strings.Contains(text, "没有系统关机")
}

func (w *WindowsExecutor) Launch(ctx context.Context, launcher store.Launcher) error {
	var cmd *exec.Cmd
	switch launcher.Kind {
	case "url":
		// The cast receiver must auto-play with sound. Regular browsers block
		// autoplay-with-audio without a user gesture, so prefer a Chromium
		// browser launched with the autoplay policy disabled in a clean app
		// window. Fall back to the default browser when none is available.
		if launcher.ID == "cast-receiver" {
			receiver := w.chromiumCastReceiverCommand(ctx, launcher.Target)
			if receiver == nil {
				return errors.New("找不到可用于媒体投屏的 Chrome、Edge、Brave 或 Chromium")
			}
			if err := startDetached(receiver); err != nil {
				return fmt.Errorf("launch cast receiver: %w", err)
			}
			return nil
		}
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", launcher.Target)
	case "command":
		cmd = exec.Command(launcher.Target)
	default:
		return fmt.Errorf("unsupported launcher kind: %s", launcher.Kind)
	}
	if err := startDetached(cmd); err != nil {
		return fmt.Errorf("launch %s: %w", launcher.Name, err)
	}
	return nil
}

func startDetached(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	// GUI launchers must outlive the HTTP request that triggered them. Releasing
	// the process handle avoids both request-context termination and handle leaks.
	_ = cmd.Process.Release()
	return nil
}

// chromiumCastReceiverCommand builds a command that opens the cast receiver in a
// dedicated Chromium app window with autoplay unlocked. A separate user-data-dir
// guarantees a fresh process so the --autoplay-policy flag actually takes effect
// even when the user already has the browser open. Returns nil when no supported
// Chromium browser is installed; media casting reports that condition explicitly.
func (w *WindowsExecutor) chromiumCastReceiverCommand(ctx context.Context, target string) *exec.Cmd {
	browser := findChromiumBrowser()
	if browser == "" {
		return nil
	}
	profileDir := filepath.Join(os.TempDir(), "caatv-cast-receiver")
	args := []string{
		"--app=" + target,
		"--autoplay-policy=no-user-gesture-required",
		"--user-data-dir=" + profileDir,
		"--start-fullscreen",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-session-crashed-bubble",
	}
	if display, ok := w.castReceiverLaunchDisplay(ctx, target); ok && display.Width > 0 && display.Height > 0 {
		args = append(args,
			fmt.Sprintf("--window-position=%d,%d", display.X, display.Y),
			fmt.Sprintf("--window-size=%d,%d", display.Width, display.Height),
		)
	}
	return exec.Command(browser, args...)
}

func (w *WindowsExecutor) castReceiverLaunchDisplay(ctx context.Context, target string) (DisplayInfo, bool) {
	if parsed, err := url.Parse(target); err == nil {
		if displayID := strings.TrimSpace(parsed.Query().Get("caatvDisplay")); displayID != "" {
			if display, err := w.displayByID(ctx, displayID); err == nil {
				return display, true
			}
			return DisplayInfo{}, false
		}
	}
	displays, err := w.Displays(ctx)
	if err != nil || len(displays) == 0 {
		return DisplayInfo{}, false
	}
	for _, display := range displays {
		if display.Primary {
			return display, true
		}
	}
	return displays[0], true
}

// PresentCastReceiver binds the CAATV receiver to its dedicated browser profile,
// waits for the titled app window, then moves and foregrounds that specific HWND.
// It never moves the user's unrelated foreground app.
func (w *WindowsExecutor) PresentCastReceiver(ctx context.Context, displayID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	display, ok := w.castReceiverPresentationDisplay(ctx, displayID)
	if !ok {
		return errors.New("找不到投屏接收显示器")
	}
	profileDir := strings.ReplaceAll(filepath.Join(os.TempDir(), "caatv-cast-receiver"), "'", "''")
	script := fmt.Sprintf(`Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class CAATVCastWindow {
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
  [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr hWnd, int nCmdShow);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr hWnd, int x, int y, int width, int height, bool repaint);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hWnd, IntPtr after, int x, int y, int width, int height, uint flags);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hWnd, out RECT rect);
  [DllImport("user32.dll")] public static extern IntPtr SetThreadDpiAwarenessContext(IntPtr value);
}
'@; try { if ([CAATVCastWindow]::SetThreadDpiAwarenessContext([IntPtr](-4)) -eq [IntPtr]::Zero) { exit 3 } } catch { exit 3 }; $needle = '%s'; $targetX = %d; $targetY = %d; $targetWidth = %d; $targetHeight = %d; $result = 1; $deadline = [DateTime]::UtcNow.AddSeconds(5); do { $p = Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and $_.CommandLine -like ('*' + $needle + '*') } | ForEach-Object { Get-Process -Id $_.ProcessId -ErrorAction SilentlyContinue } | Where-Object { $_.MainWindowHandle -ne 0 -and $_.MainWindowTitle -like '*CAATV Cast*' } | Sort-Object StartTime -Descending | Select-Object -First 1; if ($p) { $h = $p.MainWindowHandle; [CAATVCastWindow]::ShowWindowAsync($h, 9) | Out-Null; $moved = [CAATVCastWindow]::MoveWindow($h, $targetX, $targetY, $targetWidth, $targetHeight, $true); [CAATVCastWindow]::ShowWindowAsync($h, 3) | Out-Null; $top = [CAATVCastWindow]::SetWindowPos($h, [IntPtr](-1), $targetX, $targetY, $targetWidth, $targetHeight, 0x0040); $untop = [CAATVCastWindow]::SetWindowPos($h, [IntPtr](-2), $targetX, $targetY, $targetWidth, $targetHeight, 0x0040); [CAATVCastWindow]::BringWindowToTop($h) | Out-Null; [CAATVCastWindow]::SetForegroundWindow($h) | Out-Null; Start-Sleep -Milliseconds 80; $rect = New-Object 'CAATVCastWindow+RECT'; $rectOK = [CAATVCastWindow]::GetWindowRect($h, [ref]$rect); $centerX = [int](($rect.Left + $rect.Right) / 2); $centerY = [int](($rect.Top + $rect.Bottom) / 2); $inside = $centerX -ge $targetX -and $centerX -lt ($targetX + $targetWidth) -and $centerY -ge $targetY -and $centerY -lt ($targetY + $targetHeight); $intersectionWidth = [Math]::Max(0, [Math]::Min($rect.Right, $targetX + $targetWidth) - [Math]::Max($rect.Left, $targetX)); $intersectionHeight = [Math]::Max(0, [Math]::Min($rect.Bottom, $targetY + $targetHeight) - [Math]::Max($rect.Top, $targetY)); $displayCoverage = ([double]$intersectionWidth * [double]$intersectionHeight) / [Math]::Max(1, [double]$targetWidth * [double]$targetHeight); $visible = [CAATVCastWindow]::IsWindowVisible($h); if ($moved -and $top -and $untop -and $rectOK -and $visible -and $inside -and $displayCoverage -ge 0.90) { exit 0 }; $result = 2 }; Start-Sleep -Milliseconds 120 } while ([DateTime]::UtcNow -lt $deadline); exit $result`, profileDir, display.X, display.Y, display.Width, display.Height)
	commandCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("present cast receiver: %w", err)
	}
	return nil
}

// CloseCastReceiver closes only Chromium processes using CAATV's dedicated
// receiver profile. Regular Chrome / Edge windows use another profile and are
// never matched by this cleanup.
func (w *WindowsExecutor) CloseCastReceiver(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	profileDir := strings.ReplaceAll(filepath.Join(os.TempDir(), "caatv-cast-receiver"), "'", "''")
	script := fmt.Sprintf(`$needle = '%s'; $matches = @(Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and $_.CommandLine -like ('*' + $needle + '*') }); $matches | ForEach-Object { $p = Get-Process -Id $_.ProcessId -ErrorAction SilentlyContinue; if ($p -and $p.MainWindowHandle -ne 0) { $null = $p.CloseMainWindow() } }; if ($matches.Count -gt 0) { Start-Sleep -Milliseconds 350; Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and $_.CommandLine -like ('*' + $needle + '*') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; Start-Sleep -Milliseconds 180 }; $remaining = @(Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and $_.CommandLine -like ('*' + $needle + '*') }); if ($remaining.Count -gt 0) { exit 2 }; exit 0`, profileDir)
	commandCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("close cast receiver: %w", err)
	}
	return nil
}

func (w *WindowsExecutor) OpenCastExternal(ctx context.Context, targetURL, displayID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := w.CloseCastExternal(ctx); err != nil {
		return &CastWindowCleanupError{Err: err}
	}
	browser := findChromiumBrowser()
	if browser == "" {
		return errors.New("找不到可用于网页投屏的 Chromium 浏览器")
	}
	display, ok := w.castReceiverPresentationDisplay(ctx, displayID)
	if !ok {
		return errors.New("找不到网页投屏显示器")
	}
	profileDir := filepath.Join(os.TempDir(), "caatv-cast-page")
	cmd := exec.Command(browser,
		"--app="+targetURL,
		"--new-window",
		"--user-data-dir="+profileDir,
		"--start-fullscreen",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-session-crashed-bubble",
		fmt.Sprintf("--window-position=%d,%d", display.X, display.Y),
		fmt.Sprintf("--window-size=%d,%d", display.Width, display.Height),
	)
	if err := startDetached(cmd); err != nil {
		return fmt.Errorf("launch cast page: %w", err)
	}
	return w.PresentCastExternal(ctx, displayID)
}

func (w *WindowsExecutor) PresentCastExternal(ctx context.Context, displayID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	display, ok := w.castReceiverPresentationDisplay(ctx, displayID)
	if !ok {
		return errors.New("找不到网页投屏显示器")
	}
	profileDir := strings.ReplaceAll(filepath.Join(os.TempDir(), "caatv-cast-page"), "'", "''")
	script := fmt.Sprintf(`Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class CAATVCastPageWindow {
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
  [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr hWnd, int nCmdShow);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr hWnd, int x, int y, int width, int height, bool repaint);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hWnd, IntPtr after, int x, int y, int width, int height, uint flags);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hWnd, out RECT rect);
  [DllImport("user32.dll")] public static extern IntPtr SetThreadDpiAwarenessContext(IntPtr value);
}
'@; try { if ([CAATVCastPageWindow]::SetThreadDpiAwarenessContext([IntPtr](-4)) -eq [IntPtr]::Zero) { exit 3 } } catch { exit 3 }; $needle = '%s'; $targetX = %d; $targetY = %d; $targetWidth = %d; $targetHeight = %d; $result = 1; $deadline = [DateTime]::UtcNow.AddSeconds(5); do { $p = Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and $_.CommandLine -like ('*' + $needle + '*') } | ForEach-Object { Get-Process -Id $_.ProcessId -ErrorAction SilentlyContinue } | Where-Object { $_.MainWindowHandle -ne 0 } | Sort-Object StartTime -Descending | Select-Object -First 1; if ($p) { $h = $p.MainWindowHandle; [CAATVCastPageWindow]::ShowWindowAsync($h, 9) | Out-Null; $moved = [CAATVCastPageWindow]::MoveWindow($h, $targetX, $targetY, $targetWidth, $targetHeight, $true); [CAATVCastPageWindow]::ShowWindowAsync($h, 3) | Out-Null; $top = [CAATVCastPageWindow]::SetWindowPos($h, [IntPtr](-1), $targetX, $targetY, $targetWidth, $targetHeight, 0x0040); $untop = [CAATVCastPageWindow]::SetWindowPos($h, [IntPtr](-2), $targetX, $targetY, $targetWidth, $targetHeight, 0x0040); [CAATVCastPageWindow]::BringWindowToTop($h) | Out-Null; [CAATVCastPageWindow]::SetForegroundWindow($h) | Out-Null; Start-Sleep -Milliseconds 80; $rect = New-Object 'CAATVCastPageWindow+RECT'; $rectOK = [CAATVCastPageWindow]::GetWindowRect($h, [ref]$rect); $centerX = [int](($rect.Left + $rect.Right) / 2); $centerY = [int](($rect.Top + $rect.Bottom) / 2); $inside = $centerX -ge $targetX -and $centerX -lt ($targetX + $targetWidth) -and $centerY -ge $targetY -and $centerY -lt ($targetY + $targetHeight); $intersectionWidth = [Math]::Max(0, [Math]::Min($rect.Right, $targetX + $targetWidth) - [Math]::Max($rect.Left, $targetX)); $intersectionHeight = [Math]::Max(0, [Math]::Min($rect.Bottom, $targetY + $targetHeight) - [Math]::Max($rect.Top, $targetY)); $displayCoverage = ([double]$intersectionWidth * [double]$intersectionHeight) / [Math]::Max(1, [double]$targetWidth * [double]$targetHeight); $visible = [CAATVCastPageWindow]::IsWindowVisible($h); if ($moved -and $top -and $untop -and $rectOK -and $visible -and $inside -and $displayCoverage -ge 0.90) { exit 0 }; $result = 2 }; Start-Sleep -Milliseconds 120 } while ([DateTime]::UtcNow -lt $deadline); exit $result`, profileDir, display.X, display.Y, display.Width, display.Height)
	commandCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("present cast page: %w", err)
	}
	return nil
}

func (w *WindowsExecutor) CloseCastExternal(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	profileDir := strings.ReplaceAll(filepath.Join(os.TempDir(), "caatv-cast-page"), "'", "''")
	script := fmt.Sprintf(`$needle = '%s'; $matches = @(Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and $_.CommandLine -like ('*' + $needle + '*') }); $matches | ForEach-Object { $p = Get-Process -Id $_.ProcessId -ErrorAction SilentlyContinue; if ($p -and $p.MainWindowHandle -ne 0) { $null = $p.CloseMainWindow() } }; if ($matches.Count -gt 0) { Start-Sleep -Milliseconds 350; Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and $_.CommandLine -like ('*' + $needle + '*') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; Start-Sleep -Milliseconds 180 }; $remaining = @(Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.Name -match '^(chrome|msedge|brave|chromium)\.exe$' -and $_.CommandLine -like ('*' + $needle + '*') }); if ($remaining.Count -gt 0) { exit 2 }; exit 0`, profileDir)
	commandCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("close cast page: %w", err)
	}
	return nil
}

func (w *WindowsExecutor) castReceiverPresentationDisplay(ctx context.Context, displayID string) (DisplayInfo, bool) {
	if strings.TrimSpace(displayID) != "" {
		if display, err := w.displayByID(ctx, displayID); err == nil {
			return display, true
		}
		return DisplayInfo{}, false
	}
	displays, err := w.Displays(ctx)
	if err != nil || len(displays) == 0 {
		return DisplayInfo{}, false
	}
	for _, display := range displays {
		if display.Primary {
			return display, true
		}
	}
	return displays[0], true
}

func findChromiumBrowser() string {
	roots := make([]string, 0, 3)
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
		if dir := os.Getenv(env); dir != "" {
			roots = append(roots, dir)
		}
	}
	candidates := []string{
		`Google\Chrome\Application\chrome.exe`,
		`Microsoft\Edge\Application\msedge.exe`,
		`BraveSoftware\Brave-Browser\Application\brave.exe`,
		`Chromium\Application\chrome.exe`,
	}
	for _, suffix := range candidates {
		for _, root := range roots {
			path := filepath.Join(root, suffix)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path
			}
		}
	}
	return ""
}

func (w *WindowsExecutor) StartTVMode(ctx context.Context, launcher store.Launcher, fullscreenKey string) error {
	if err := w.Launch(ctx, launcher); err != nil {
		return err
	}
	if fullscreenKey == "" {
		return nil
	}
	time.Sleep(900 * time.Millisecond)
	return w.KeyTap(ctx, fullscreenKey, nil)
}

func (w *WindowsExecutor) fireMouse(_ context.Context, flag uintptr) error {
	_, _, err := procMouseEvent.Call(flag, 0, 0, 0, 0)
	if err != syscall.Errno(0) {
		return fmt.Errorf("mouse event: %w", err)
	}
	return nil
}

func (w *WindowsExecutor) setBrightness(ctx context.Context, level int) error {
	if level < 0 {
		level = 0
	}
	if level > 100 {
		level = 100
	}
	script := fmt.Sprintf(
		`$m = Get-WmiObject -Namespace root/WMI -Class WmiMonitorBrightnessMethods -ErrorAction Stop; if (-not $m) { throw 'brightness control unavailable' }; $m.WmiSetBrightness(1, %d) | Out-Null`,
		level,
	)
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("set brightness: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (w *WindowsExecutor) setDisplayPower(power int32) error {
	_, _, err := procSendMessage.Call(
		uintptr(hwndBroadcast),
		uintptr(wmSysCommand),
		uintptr(scMonitorPower),
		uintptr(uint32(power)),
	)
	if err != syscall.Errno(0) {
		return fmt.Errorf("display power: %w", err)
	}
	return nil
}

func (w *WindowsExecutor) setDisplayDDCPower(ctx context.Context, target string, power uint32) error {
	return w.setDisplayVCPFeature(ctx, target, vcpCodePowerMode, power, "power")
}

func (w *WindowsExecutor) setDisplayDDCBrightness(ctx context.Context, target string, level int) error {
	return w.setDisplayVCPFeature(ctx, target, vcpCodeBrightness, clampPercent(level), "brightness")
}

func (w *WindowsExecutor) setDisplayDDCContrast(ctx context.Context, target string, level int) error {
	return w.setDisplayVCPFeature(ctx, target, vcpCodeContrast, clampPercent(level), "contrast")
}

func (w *WindowsExecutor) setDisplayDDCVolume(ctx context.Context, target string, level int) error {
	return w.setDisplayVCPFeature(ctx, target, vcpCodeVolume, clampPercent(level), "volume")
}

func (w *WindowsExecutor) setDisplayDDCInput(ctx context.Context, target string, source string) error {
	value, ok := displayInputSourceValue(source)
	if !ok {
		return fmt.Errorf("unsupported display input source: %s", source)
	}
	return w.setDisplayVCPFeature(ctx, target, vcpCodeInputSource, value, "input")
}

func (w *WindowsExecutor) setDisplayDDCVCP(ctx context.Context, target string, code uint32, value uint32) error {
	return w.setDisplayVCPFeature(ctx, target, code, value, fmt.Sprintf("VCP 0x%02X", code))
}

func clampPercent(level int) uint32 {
	if level < 0 {
		return 0
	}
	if level > 100 {
		return 100
	}
	return uint32(level)
}

func (w *WindowsExecutor) DisplayCapabilities(ctx context.Context, target string) (DisplayCapabilities, error) {
	if err := ctx.Err(); err != nil {
		return DisplayCapabilities{}, err
	}
	display, err := w.displayByID(ctx, target)
	if err != nil {
		return DisplayCapabilities{}, err
	}
	hmonitor, err := w.monitorHandleForDisplay(display)
	if err != nil {
		return DisplayCapabilities{}, err
	}

	var count uint32
	result, _, callErr := procPhysicalCount.Call(hmonitor, uintptr(unsafe.Pointer(&count)))
	if result == 0 {
		return unsupportedDisplayCapabilities(display, displayDDCFailureMessage(display, "hardware", callErr)), nil
	}
	if count == 0 {
		return unsupportedDisplayCapabilities(display, displayDDCFailureMessage(display, "hardware", nil)), nil
	}

	monitors := make([]physicalMonitor, count)
	result, _, callErr = procPhysicalMonitors.Call(
		hmonitor,
		uintptr(count),
		uintptr(unsafe.Pointer(&monitors[0])),
	)
	if result == 0 {
		return unsupportedDisplayCapabilities(display, displayDDCFailureMessage(display, "hardware", callErr)), nil
	}
	defer procDestroyMonitors.Call(uintptr(count), uintptr(unsafe.Pointer(&monitors[0])))

	brightness := probeDisplayVCPFeature(display, monitors, vcpCodeBrightness, "brightness")
	contrast := probeDisplayVCPFeature(display, monitors, vcpCodeContrast, "contrast")
	inputSource := probeDisplayVCPFeature(display, monitors, vcpCodeInputSource, "input")
	volume := probeDisplayVCPFeature(display, monitors, vcpCodeVolume, "volume")
	power := probeDisplayVCPFeature(display, monitors, vcpCodePowerMode, "power")
	supported := brightness.Supported || contrast.Supported || inputSource.Supported || volume.Supported || power.Supported
	message := ""
	if !supported {
		message = brightness.Message
		if message == "" {
			message = contrast.Message
		}
		if message == "" {
			message = inputSource.Message
		}
		if message == "" {
			message = volume.Message
		}
		if message == "" {
			message = power.Message
		}
		if message == "" {
			message = "DDC/CI not supported"
		}
	}
	return DisplayCapabilities{
		TargetID:         display.ID,
		DisplayIndex:     display.Index,
		DisplayName:      display.Name,
		PhysicalMonitors: int(count),
		Supported:        supported,
		Brightness:       brightness,
		Contrast:         contrast,
		InputSource:      inputSource,
		Volume:           volume,
		Power:            power,
		Message:          message,
	}, nil
}

func unsupportedDisplayCapabilities(display DisplayInfo, message string) DisplayCapabilities {
	return DisplayCapabilities{
		TargetID:     display.ID,
		DisplayIndex: display.Index,
		DisplayName:  display.Name,
		Supported:    false,
		Message:      message,
		Brightness:   DisplayFeatureProbe{Message: message},
		Contrast:     DisplayFeatureProbe{Message: message},
		InputSource:  DisplayFeatureProbe{Message: message},
		Volume:       DisplayFeatureProbe{Message: message},
		Power:        DisplayFeatureProbe{Message: message},
	}
}

func probeDisplayVCPFeature(display DisplayInfo, monitors []physicalMonitor, code uint32, label string) DisplayFeatureProbe {
	firstMessage := ""
	for _, monitor := range monitors {
		var valueType uint32
		var current uint32
		var maximum uint32
		result, _, callErr := procGetVCPFeature.Call(
			monitor.Handle,
			uintptr(code),
			uintptr(unsafe.Pointer(&valueType)),
			uintptr(unsafe.Pointer(&current)),
			uintptr(unsafe.Pointer(&maximum)),
		)
		if result != 0 {
			return DisplayFeatureProbe{
				Supported: true,
				Current:   current,
				Maximum:   maximum,
			}
		}
		if firstMessage == "" {
			description := utf16String(monitor.Description[:])
			firstMessage = displayDDCFailureMessage(display, label, callErr)
			if description != "" && !displayDDCAccessDenied(callErr) {
				firstMessage = fmt.Sprintf("%s（%s）", firstMessage, description)
			}
		}
	}
	message := firstMessage
	if message == "" {
		message = displayDDCFailureMessage(display, label, nil)
	}
	return DisplayFeatureProbe{Message: message}
}

func (w *WindowsExecutor) setDisplayVCPFeature(ctx context.Context, target string, code uint32, value uint32, label string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	display, err := w.displayByID(ctx, target)
	if err != nil {
		return err
	}
	hmonitor, err := w.monitorHandleForDisplay(display)
	if err != nil {
		return err
	}

	var count uint32
	result, _, callErr := procPhysicalCount.Call(hmonitor, uintptr(unsafe.Pointer(&count)))
	if result == 0 {
		return errors.New(displayDDCFailureMessage(display, label, callErr))
	}
	if count == 0 {
		return errors.New(displayDDCFailureMessage(display, label, nil))
	}

	monitors := make([]physicalMonitor, count)
	result, _, callErr = procPhysicalMonitors.Call(
		hmonitor,
		uintptr(count),
		uintptr(unsafe.Pointer(&monitors[0])),
	)
	if result == 0 {
		return errors.New(displayDDCFailureMessage(display, label, callErr))
	}
	defer procDestroyMonitors.Call(uintptr(count), uintptr(unsafe.Pointer(&monitors[0])))

	success := 0
	var firstErr error
	for _, monitor := range monitors {
		if err := ctx.Err(); err != nil {
			return err
		}
		result, _, callErr = procSetVCPFeature.Call(
			monitor.Handle,
			uintptr(code),
			uintptr(value),
		)
		if result != 0 {
			success++
			continue
		}
		if firstErr == nil {
			firstErr = errors.New(displayDDCFailureMessage(display, label, callErr))
		}
	}
	if success == 0 {
		if firstErr != nil {
			return firstErr
		}
		return fmt.Errorf("DDC/CI %s command failed for E%d", label, display.Index)
	}
	return nil
}

func displayDDCFailureMessage(display DisplayInfo, label string, err error) string {
	feature := displayDDCFeatureLabel(label)
	displayLabel := "显示器"
	if display.Index > 0 {
		displayLabel = fmt.Sprintf("E%d", display.Index)
	}
	if display.Alias != "" {
		displayLabel = fmt.Sprintf("%s %s", displayLabel, display.Alias)
	}
	prefix := fmt.Sprintf("%s DDC/CI %s不可用", displayLabel, feature)
	if displayDDCAccessDenied(err) {
		return prefix + "：Windows 返回访问被拒绝，通常表示该显示器、电视或转接链路未开放 DDC/CI，不是手机权限问题"
	}
	if errno, ok := displayDDCErrno(err); ok && errno == 0 {
		return prefix + "：显示器或转接链路未返回该能力"
	}
	if err != nil {
		return fmt.Sprintf("%s：%v", prefix, err)
	}
	return prefix + "：未发现可用的物理显示器控制通道"
}

func displayDDCFeatureLabel(label string) string {
	normalized := strings.TrimSpace(label)
	switch strings.ToLower(normalized) {
	case "brightness":
		return "亮度"
	case "contrast":
		return "对比度"
	case "input", "inputsource", "input_source":
		return "输入源"
	case "volume":
		return "音量"
	case "power":
		return "电源"
	default:
		if strings.HasPrefix(strings.ToLower(normalized), "vcp") {
			return normalized
		}
		return "硬件控制"
	}
}

func displayDDCAccessDenied(err error) bool {
	errno, ok := displayDDCErrno(err)
	return ok && errno == syscall.ERROR_ACCESS_DENIED
}

func displayDDCErrno(err error) (syscall.Errno, bool) {
	if err == nil {
		return 0, false
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno, true
	}
	return 0, false
}

func parseDisplayLevelAction(value string) (int, string, bool) {
	levelText, target, ok := strings.Cut(value, "_")
	if !ok || target == "" {
		return 0, "", false
	}
	level, err := strconv.Atoi(levelText)
	if err != nil {
		return 0, "", false
	}
	return level, target, true
}

func parseDisplayInputAction(value string) (string, string, bool) {
	source, target, ok := strings.Cut(value, "_")
	if !ok || strings.TrimSpace(source) == "" || strings.TrimSpace(target) == "" {
		return "", "", false
	}
	return source, target, true
}

func parseDisplayVCPAction(value string) (uint32, uint32, string, bool) {
	codeText, rest, ok := strings.Cut(value, "_")
	if !ok {
		return 0, 0, "", false
	}
	valueText, target, ok := strings.Cut(rest, "_")
	if !ok || strings.TrimSpace(target) == "" {
		return 0, 0, "", false
	}
	code, err := parseVCPNumber(codeText)
	if err != nil {
		return 0, 0, "", false
	}
	featureValue, err := parseVCPNumber(valueText)
	if err != nil {
		return 0, 0, "", false
	}
	return code, featureValue, target, true
}

func parseVCPNumber(value string) (uint32, error) {
	text := strings.TrimSpace(value)
	if text == "" {
		return 0, fmt.Errorf("empty VCP number")
	}
	base := 10
	digits := text
	if strings.HasPrefix(strings.ToLower(digits), "0x") {
		base = 16
		digits = digits[2:]
	} else if strings.ContainsAny(strings.ToLower(digits), "abcdef") {
		base = 16
	}
	parsed, err := strconv.ParseUint(digits, base, 32)
	if err != nil {
		return 0, err
	}
	return uint32(parsed), nil
}

func displayInputSourceValue(source string) (uint32, bool) {
	if value, err := parseVCPNumber(source); err == nil {
		return value, true
	}
	key := normalizeDisplayInputSource(source)
	values := map[string]uint32{
		"vga":          0x01,
		"vga1":         0x01,
		"dvi":          0x03,
		"dvi1":         0x03,
		"dvi2":         0x04,
		"displayport":  0x0F,
		"displayport1": 0x0F,
		"dp":           0x0F,
		"dp1":          0x0F,
		"displayport2": 0x10,
		"dp2":          0x10,
		"hdmi":         0x11,
		"hdmi1":        0x11,
		"hdmi2":        0x12,
		"usbc":         0x1B,
		"typec":        0x1B,
	}
	value, ok := values[key]
	return value, ok
}

func normalizeDisplayInputSource(source string) string {
	replacer := strings.NewReplacer(" ", "", "-", "", "_", "", "/", "")
	return strings.ToLower(replacer.Replace(strings.TrimSpace(source)))
}

func (w *WindowsExecutor) identifyDisplay(ctx context.Context, target string) error {
	display, err := w.displayByID(ctx, target)
	if err != nil {
		return err
	}
	return w.identifyDisplays(ctx, []DisplayInfo{display})
}

func (w *WindowsExecutor) identifyAllDisplays(ctx context.Context) error {
	displays, err := w.Displays(ctx)
	if err != nil {
		return err
	}
	if len(displays) == 0 {
		return errors.New("no display found")
	}
	return w.identifyDisplays(ctx, displays)
}

func (w *WindowsExecutor) identifyDisplays(ctx context.Context, displays []DisplayInfo) error {
	var builder strings.Builder
	builder.WriteString("Add-Type -AssemblyName System.Windows.Forms; Add-Type -AssemblyName System.Drawing; $forms = @();")
	for _, display := range displays {
		label := fmt.Sprintf("E%d", display.Index)
		if display.Name != "" {
			label = fmt.Sprintf("%s  %s", label, display.Name)
		}
		fmt.Fprintf(
			&builder,
			`$f = New-Object Windows.Forms.Form; $f.FormBorderStyle = 'None'; $f.StartPosition = 'Manual'; $f.TopMost = $true; $f.BackColor = [Drawing.Color]::FromArgb(16, 22, 28); $f.Opacity = 0.92; $f.Bounds = New-Object Drawing.Rectangle(%d, %d, %d, %d); $label = New-Object Windows.Forms.Label; $label.Dock = 'Fill'; $label.TextAlign = 'MiddleCenter'; $label.ForeColor = [Drawing.Color]::White; $label.BackColor = [Drawing.Color]::FromArgb(16, 22, 28); $label.Font = New-Object Drawing.Font('Segoe UI', 64, [Drawing.FontStyle]::Bold); $label.Text = '%s'; $f.Controls.Add($label); $forms += $f; $f.Show();`,
			display.X,
			display.Y,
			maxInt(display.Width, 640),
			maxInt(display.Height, 360),
			escapePowerShellSingle(label),
		)
	}
	builder.WriteString(`$timer = New-Object Windows.Forms.Timer; $timer.Interval = 2200; $timer.Add_Tick({ $timer.Stop(); foreach ($f in $forms) { $f.Close() }; [Windows.Forms.Application]::ExitThread() }); $timer.Start(); [Windows.Forms.Application]::Run();`)
	script := builder.String()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("identify display: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (w *WindowsExecutor) moveForegroundWindowToDisplay(ctx context.Context, target string) error {
	display, err := w.displayByID(ctx, target)
	if err != nil {
		return err
	}
	_ = ctx
	hwnd, _, callErr := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return fmt.Errorf("get foreground window: %w", callErr)
	}
	_, _, _ = procShowWindow.Call(hwnd, uintptr(showWindowRestore))
	result, _, moveErr := procMoveWindow.Call(
		hwnd,
		uintptr(int32(display.X)),
		uintptr(int32(display.Y)),
		uintptr(int32(maxInt(display.Width, 800))),
		uintptr(int32(maxInt(display.Height, 600))),
		1,
	)
	if result == 0 {
		return fmt.Errorf("move foreground window: %w", moveErr)
	}
	_, _, _ = procShowWindow.Call(hwnd, uintptr(showWindowMaximize))
	return nil
}

func (w *WindowsExecutor) maximizeForegroundWindow(_ context.Context) error {
	hwnd, _, callErr := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return fmt.Errorf("get foreground window: %w", callErr)
	}
	result, _, showErr := procShowWindow.Call(hwnd, uintptr(showWindowMaximize))
	if result == 0 {
		return fmt.Errorf("maximize foreground window: %w", showErr)
	}
	return nil
}

func (w *WindowsExecutor) displayByID(ctx context.Context, target string) (DisplayInfo, error) {
	target = strings.ToLower(strings.TrimSpace(target))
	displays, err := w.Displays(ctx)
	if err != nil {
		return DisplayInfo{}, err
	}
	for _, display := range displays {
		index := strconv.Itoa(display.Index)
		if target == display.ID || target == index || target == "e"+index || target == strings.ToLower(display.DeviceName) {
			return display, nil
		}
	}
	return DisplayInfo{}, fmt.Errorf("display not found: %s", target)
}

func (w *WindowsExecutor) displayContainingRect(ctx context.Context, rect monitorRect) (DisplayInfo, bool) {
	displays, err := w.Displays(ctx)
	if err != nil {
		return DisplayInfo{}, false
	}
	centerX := int(rect.Left + (rect.Right-rect.Left)/2)
	centerY := int(rect.Top + (rect.Bottom-rect.Top)/2)
	for _, display := range displays {
		if pointInsideDisplay(centerX, centerY, display) {
			return display, true
		}
	}
	bestArea := 0
	var best DisplayInfo
	for _, display := range displays {
		area := rectDisplayIntersectionArea(rect, display)
		if area > bestArea {
			bestArea = area
			best = display
		}
	}
	if bestArea > 0 {
		return best, true
	}
	for _, display := range displays {
		if display.Primary {
			return display, true
		}
	}
	if len(displays) > 0 {
		return displays[0], true
	}
	return DisplayInfo{}, false
}

func pointInsideDisplay(x, y int, display DisplayInfo) bool {
	return x >= display.X &&
		y >= display.Y &&
		x < display.X+display.Width &&
		y < display.Y+display.Height
}

func rectDisplayIntersectionArea(rect monitorRect, display DisplayInfo) int {
	left := maxInt(int(rect.Left), display.X)
	top := maxInt(int(rect.Top), display.Y)
	right := minInt(int(rect.Right), display.X+display.Width)
	bottom := minInt(int(rect.Bottom), display.Y+display.Height)
	if right <= left || bottom <= top {
		return 0
	}
	return (right - left) * (bottom - top)
}

func (w *WindowsExecutor) monitorHandleForDisplay(display DisplayInfo) (uintptr, error) {
	search := monitorSearch{display: display}
	callback := syscall.NewCallback(func(hmonitor, hdcMonitor, rectPtr, data uintptr) uintptr {
		item := (*monitorSearch)(unsafe.Pointer(data))
		var info monitorInfoEx
		info.CbSize = uint32(unsafe.Sizeof(info))
		result, _, _ := procGetMonitorInfo.Call(hmonitor, uintptr(unsafe.Pointer(&info)))
		if result == 0 {
			return 1
		}
		deviceName := utf16String(info.Device[:])
		if monitorMatchesDisplay(item.display, deviceName, info.Monitor) {
			item.handle = hmonitor
			return 0
		}
		return 1
	})
	result, _, callErr := procEnumDisplayMonitors.Call(
		0,
		0,
		callback,
		uintptr(unsafe.Pointer(&search)),
	)
	if search.handle != 0 {
		return search.handle, nil
	}
	if result == 0 {
		return 0, fmt.Errorf("enum display monitors: %w", callErr)
	}
	return 0, fmt.Errorf("monitor handle not found for E%d", display.Index)
}

type monitorSearch struct {
	display DisplayInfo
	handle  uintptr
}

func monitorMatchesDisplay(display DisplayInfo, deviceName string, rect monitorRect) bool {
	if deviceName != "" && strings.EqualFold(deviceName, display.DeviceName) {
		return true
	}
	if display.Width <= 0 || display.Height <= 0 {
		return false
	}
	return int(rect.Left) == display.X &&
		int(rect.Top) == display.Y &&
		int(rect.Right-rect.Left) == display.Width &&
		int(rect.Bottom-rect.Top) == display.Height
}

func (w *WindowsExecutor) displayForPreview(ctx context.Context, target string) (DisplayInfo, error) {
	target = strings.TrimSpace(target)
	displays, err := w.Displays(ctx)
	if err != nil {
		return DisplayInfo{}, err
	}
	if target != "" {
		return w.displayByID(ctx, target)
	}
	if len(displays) == 0 {
		return DisplayInfo{}, fmt.Errorf("display not found")
	}
	for _, display := range displays {
		if display.Primary {
			return display, nil
		}
	}
	return displays[0], nil
}

func (w *WindowsExecutor) wakeDisplay() error {
	if err := w.setDisplayPower(-1); err != nil {
		return err
	}
	pos, err := currentPointer()
	if err != nil {
		return nil
	}
	_, _, _ = procSetCursor.Call(uintptr(pos.X+1), uintptr(pos.Y))
	_, _, _ = procSetCursor.Call(uintptr(pos.X), uintptr(pos.Y))
	return nil
}

func utf16String(values []uint16) string {
	for idx, value := range values {
		if value == 0 {
			return syscall.UTF16ToString(values[:idx])
		}
	}
	return syscall.UTF16ToString(values)
}

func windowTitle(hwnd uintptr) string {
	length, _, _ := procGetWindowTextLength.Call(hwnd)
	if length == 0 {
		return ""
	}
	buffer := make([]uint16, int(length)+1)
	result, _, _ := procGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	if result == 0 {
		return ""
	}
	return syscall.UTF16ToString(buffer[:result])
}

func windowClassName(hwnd uintptr) string {
	buffer := make([]uint16, 256)
	result, _, _ := procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	if result == 0 {
		return ""
	}
	return syscall.UTF16ToString(buffer[:result])
}

func processName(pid uint32) string {
	if pid == 0 {
		return ""
	}
	handle, _, _ := procOpenProcess.Call(uintptr(processQueryLimitedInformation), 0, uintptr(pid))
	if handle == 0 {
		return ""
	}
	defer procCloseHandle.Call(handle)

	buffer := make([]uint16, 32768)
	size := uint32(len(buffer))
	result, _, _ := procQueryFullProcess.Call(handle, 0, uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&size)))
	if result == 0 || size == 0 {
		return ""
	}
	return filepath.Base(syscall.UTF16ToString(buffer[:size]))
}

func escapePowerShellSingle(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func windowRect(hwnd uintptr) (monitorRect, error) {
	var rect monitorRect
	result, _, err := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	if result == 0 {
		return monitorRect{}, fmt.Errorf("get window rect: %w", err)
	}
	return rect, nil
}

func currentPointer() (point, error) {
	var pos point
	result, _, err := procGetCursor.Call(uintptr(unsafe.Pointer(&pos)))
	if result == 0 {
		return point{}, fmt.Errorf("get cursor: %w", err)
	}
	return pos, nil
}

func mouseFlags(button string) (uintptr, uintptr, error) {
	switch strings.ToLower(strings.TrimSpace(button)) {
	case "", "left":
		return mouseEventLeftDown, mouseEventLeftUp, nil
	case "right":
		return mouseEventRightDown, mouseEventRightUp, nil
	default:
		return 0, 0, fmt.Errorf("unsupported mouse button: %s", button)
	}
}

func keyCode(key string) (byte, error) {
	key = strings.ToLower(strings.TrimSpace(key))
	switch key {
	case "enter":
		return 0x0D, nil
	case "esc", "escape":
		return 0x1B, nil
	case "tab":
		return 0x09, nil
	case "space":
		return 0x20, nil
	case "backspace":
		return 0x08, nil
	case "left":
		return 0x25, nil
	case "up":
		return 0x26, nil
	case "right":
		return 0x27, nil
	case "down":
		return 0x28, nil
	case "pageup":
		return 0x21, nil
	case "pagedown":
		return 0x22, nil
	case "f11":
		return 0x7A, nil
	case "plus":
		return 0xBB, nil
	case "minus":
		return 0xBD, nil
	case "bracketleft", "leftbracket", "[":
		return 0xDB, nil
	case "bracketright", "rightbracket", "]":
		return 0xDD, nil
	}

	if len(key) == 1 {
		ch := key[0]
		if ch >= 'a' && ch <= 'z' {
			return ch - 32, nil
		}
		if ch >= '0' && ch <= '9' {
			return ch, nil
		}
	}

	return 0, fmt.Errorf("%w: %s", errUnsupported, key)
}

func modifierCode(modifier string) (byte, bool) {
	switch strings.ToLower(strings.TrimSpace(modifier)) {
	case "ctrl", "control":
		return 0x11, true
	case "shift":
		return 0x10, true
	case "alt":
		return 0x12, true
	case "win", "meta":
		return 0x5B, true
	default:
		return 0, false
	}
}

func keyDown(vk byte) {
	_, _, _ = procKeybdEvent.Call(uintptr(vk), 0, 0, 0)
}

func keyUp(vk byte) {
	_, _, _ = procKeybdEvent.Call(uintptr(vk), 0, uintptr(keyEventFKeyUp), 0)
}

func tapVirtualKey(vk byte) {
	keyDown(vk)
	keyUp(vk)
}

func escapeSendKeys(text string) string {
	var builder strings.Builder
	for _, char := range text {
		switch char {
		case '\r':
			continue
		case '\n':
			builder.WriteString("{ENTER}")
		case '+', '^', '%', '~', '(', ')', '[', ']':
			builder.WriteString("{")
			builder.WriteRune(char)
			builder.WriteString("}")
		case '{':
			builder.WriteString("{{}")
		case '}':
			builder.WriteString("{}}")
		default:
			builder.WriteRune(char)
		}
	}
	return strings.ReplaceAll(builder.String(), "'", "''")
}
