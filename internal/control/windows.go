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
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"caatv/internal/store"
)

type WindowsExecutor struct {
	logger                     *log.Logger
	castReceiverProcessPID     atomic.Uint32
	castReceiverProcessCreated atomic.Uint64
	castReceiverWindowHWND     atomic.Uint64
	castPageInputMu            sync.Mutex
	castPageInputState         atomic.Int32
	castPageProcessPID         atomic.Uint32
	castPageProcessCreated     atomic.Uint64
	castPageWindowHWND         atomic.Uint64
	castPageRebindRequired     atomic.Bool
}

type point struct {
	X int32
	Y int32
}

type castPageInputTarget struct {
	hwnd     uintptr
	pid      uint32
	created  uint64
	required bool
}

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	procGetCursor           = user32.NewProc("GetCursorPos")
	procSetCursor           = user32.NewProc("SetCursorPos")
	procMouseEvent          = user32.NewProc("mouse_event")
	procSendNotifyMessage   = user32.NewProc("SendNotifyMessageW")
	procKeybdEvent          = user32.NewProc("keybd_event")
	procGetWindowTextLength = user32.NewProc("GetWindowTextLengthW")
	procGetWindowText       = user32.NewProc("GetWindowTextW")
	procGetClassName        = user32.NewProc("GetClassNameW")
	procGetWindowThreadPID  = user32.NewProc("GetWindowThreadProcessId")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procGetClientRect       = user32.NewProc("GetClientRect")
	procClientToScreen      = user32.NewProc("ClientToScreen")
	procEnumWindows         = user32.NewProc("EnumWindows")
	procIsWindow            = user32.NewProc("IsWindow")
	procIsWindowVisible     = user32.NewProc("IsWindowVisible")
	procIsIconic            = user32.NewProc("IsIconic")
	procBringWindowToTop    = user32.NewProc("BringWindowToTop")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procEnumDisplayDevices  = user32.NewProc("EnumDisplayDevicesW")
	procEnumDisplaySettings = user32.NewProc("EnumDisplaySettingsW")
	procEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procEnumWindows         = user32.NewProc("EnumWindows")
	procIsWindowVisible     = user32.NewProc("IsWindowVisible")
	procIsIconic            = user32.NewProc("IsIconic")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop    = user32.NewProc("BringWindowToTop")
	procAttachThreadInput   = user32.NewProc("AttachThreadInput")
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
	procGetCurrentThreadID  = kernel32.NewProc("GetCurrentThreadId")
	errUnsupported          = fmt.Errorf("unsupported key")
)

const (
	mouseEventLeftDown  = 0x0002
	mouseEventLeftUp    = 0x0004
	mouseEventRightDown = 0x0008
	mouseEventRightUp   = 0x0010
	mouseEventMove      = 0x0001
	mouseEventWheel     = 0x0800

	keyEventFKeyUp = 0x0002
	virtualKeyMenu = 0x12

	hwndBroadcast  = 0xffff
	wmSysCommand   = 0x0112
	scMonitorPower = 0xF170

	displayDeviceAttachedToDesktop = 0x00000001
	displayDevicePrimaryDevice     = 0x00000004
	enumCurrentSettings            = 0xffffffff

	showWindowRestore  = 9
	showWindowMaximize = 3

	processQueryLimitedInformation      = 0x1000
	getAncestorRoot                     = 2
	castPageProfileAmbiguousProcessExit = 13
	castReceiverAmbiguousWindowExit     = 14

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
		display.ID = WindowsDisplayStableID(display.DeviceName, display.MonitorID)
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
	cmd := hiddenPowerShellCommandContext(ctx, script)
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

func (w *WindowsExecutor) MovePointer(ctx context.Context, dx, dy float64) error {
	return w.withCastPageInputTarget(ctx, func(target castPageInputTarget) error {
		pos, err := currentPointer()
		if err != nil {
			return err
		}

		x := int32(math.Round(float64(pos.X) + dx))
		y := int32(math.Round(float64(pos.Y) + dy))
		if target.required {
			rect, err := castPageInputClientBounds(target.hwnd)
			if err != nil {
				return fmt.Errorf("读取网页投屏专用窗口边界失败；已拒绝输入：%w", err)
			}
			x, y, err = clampCastPagePointer(
				float64(pos.X)+dx,
				float64(pos.Y)+dy,
				rect.Left,
				rect.Top,
				rect.Right,
				rect.Bottom,
			)
			if err != nil {
				return err
			}
		}

		result, _, callErr := procSetCursor.Call(uintptr(x), uintptr(y))
		if result == 0 {
			return fmt.Errorf("set cursor: %w", callErr)
		}
		if target.required {
			return w.verifyCastPagePointerTarget(target)
		}
		return nil
	})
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
	return w.withCastPageInputTarget(ctx, func(target castPageInputTarget) error {
		for idx := 0; idx < clicks; idx++ {
			if idx > 0 && target.required {
				if err := w.focusCastPageInputWindow(ctx, target.hwnd, target.pid, target.created); err != nil {
					return err
				}
			}
			if target.required {
				if err := w.verifyCastPagePointerTarget(target); err != nil {
					return err
				}
			}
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
	})
}

func (w *WindowsExecutor) ButtonDown(ctx context.Context, button string) error {
	downFlag, _, err := mouseFlags(button)
	if err != nil {
		return err
	}
	return w.withCastPageInputTarget(ctx, func(target castPageInputTarget) error {
		if target.required {
			if err := w.verifyCastPagePointerTarget(target); err != nil {
				return err
			}
		}
		return w.fireMouse(ctx, downFlag)
	})
}

func (w *WindowsExecutor) ButtonUp(ctx context.Context, button string) error {
	_, upFlag, err := mouseFlags(button)
	if err != nil {
		return err
	}
	guardErr := w.withCastPageInputTarget(ctx, func(target castPageInputTarget) error {
		if target.required {
			if err := w.ensureCastPagePointerTarget(target, true); err != nil {
				return err
			}
		}
		return w.fireMouse(ctx, upFlag)
	})
	if guardErr == nil {
		return nil
	}
	// A failed focus check must still release an already-held global mouse
	// button. Skipping the release would leave Windows in a stuck drag state and
	// make the next physical or remote movement more dangerous than a lone up.
	if releaseErr := w.fireMouse(ctx, upFlag); releaseErr != nil {
		return errors.Join(guardErr, fmt.Errorf("释放鼠标按键失败：%w", releaseErr))
	}
	return guardErr
}

func (w *WindowsExecutor) Scroll(ctx context.Context, delta int) error {
	return w.withCastPageInputTarget(ctx, func(target castPageInputTarget) error {
		if target.required {
			if err := w.verifyCastPagePointerTarget(target); err != nil {
				return err
			}
		}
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
	})
}

func (w *WindowsExecutor) KeyTap(ctx context.Context, key string, modifiers []string) error {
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

	return w.withCastPageInputFocus(ctx, func() error {
		for _, modifier := range modifierCodes {
			keyDown(modifier)
		}
		keyDown(mainKey)
		keyUp(mainKey)
		for idx := len(modifierCodes) - 1; idx >= 0; idx-- {
			keyUp(modifierCodes[idx])
		}
		return nil
	})
}

func (w *WindowsExecutor) SendText(ctx context.Context, text string) error {
	script := fmt.Sprintf(
		`Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.SendKeys]::SendWait('%s')`,
		escapeSendKeys(text),
	)
	cmd := hiddenPowerShellCommandContext(ctx, script)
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
		if err := w.setDisplayDDCPower(ctx, strings.TrimPrefix(action, "display_power_on_"), vcpPowerOn); err == nil {
			return nil
		}
		return w.wakeDisplay()
	}
	if strings.HasPrefix(action, "display_sleep_") {
		return w.setDisplayDDCPower(ctx, strings.TrimPrefix(action, "display_sleep_"), vcpPowerOff)
	}
	if strings.HasPrefix(action, "display_wake_") {
		if err := w.setDisplayDDCPower(ctx, strings.TrimPrefix(action, "display_wake_"), vcpPowerOn); err == nil {
			return nil
		}
		return w.wakeDisplay()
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
	w.clearCastReceiverPresentationIdentity()
	display, ok := w.castReceiverPresentationDisplay(ctx, displayID)
	if !ok {
		return errors.New("找不到投屏接收显示器")
	}
	browsers := findChromiumBrowsers()
	if len(browsers) == 0 {
		return errors.New("找不到可核对投屏接收器身份的 Chromium 浏览器")
	}
	profileDir := filepath.Join(os.TempDir(), "caatv-cast-receiver")
	profilePrelude := castChromiumProfilePowerShellPrelude(profileDir, browsers, 4)
	script := fmt.Sprintf(`Add-Type @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class CAATVCastWindow {
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
  public delegate bool EnumWindowsProc(IntPtr hWnd, IntPtr lParam);
  [DllImport("user32.dll")] public static extern bool EnumWindows(EnumWindowsProc callback, IntPtr lParam);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hWnd, out uint processId);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetWindowText(IntPtr hWnd, StringBuilder text, int maxCount);
  [DllImport("user32.dll")] public static extern int GetWindowTextLength(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr hWnd, int nCmdShow);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr hWnd, int x, int y, int width, int height, bool repaint);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll", EntryPoint = "GetWindowLongW")] public static extern int GetWindowLong(IntPtr hWnd, int index);
  [DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hWnd, IntPtr after, int x, int y, int width, int height, uint flags);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hWnd, out RECT rect);
  [DllImport("user32.dll")] public static extern IntPtr SetThreadDpiAwarenessContext(IntPtr value);
  public static IntPtr[] VisibleCastWindows(int processId) {
    var windows = new List<IntPtr>();
    EnumWindows(delegate(IntPtr hWnd, IntPtr lParam) {
      uint owner;
      GetWindowThreadProcessId(hWnd, out owner);
      if (owner != (uint)processId || !IsWindowVisible(hWnd)) return true;
      int length = GetWindowTextLength(hWnd);
      if (length <= 0) return true;
      var title = new StringBuilder(length + 1);
      GetWindowText(hWnd, title, title.Capacity);
      if (title.ToString().IndexOf("CAATV Cast", StringComparison.OrdinalIgnoreCase) >= 0) windows.Add(hWnd);
      return true;
    }, IntPtr.Zero);
    return windows.ToArray();
  }
}
'@
try {
  if ([CAATVCastWindow]::SetThreadDpiAwarenessContext([IntPtr](-4)) -eq [IntPtr]::Zero) { exit 3 }
} catch { exit 3 }
%s
$targetX = %d
$targetY = %d
$targetWidth = %d
$targetHeight = %d
$result = 1
$focusFailureObserved = $false
$deadline = [DateTime]::UtcNow.AddSeconds(5)
do {
  $windowCandidates = @()
  foreach ($process in @(@(Get-CAATVProfileProcesses) | ForEach-Object { Get-Process -Id $_.ProcessId -ErrorAction SilentlyContinue })) {
    foreach ($handle in @([CAATVCastWindow]::VisibleCastWindows([int]$process.Id))) {
      $windowCandidates += [PSCustomObject]@{ Process = $process; Handle = $handle }
    }
  }
  if ($windowCandidates.Count -gt 1) {
    Write-Output ('CAATV_CAST_RECEIVER_AMBIGUOUS_WINDOW_COUNT=' + [string]$windowCandidates.Count)
    exit %d
  }
  if ($windowCandidates.Count -eq 1) {
    $candidate = $windowCandidates[0]
    $p = $candidate.Process
    $h = [IntPtr]$candidate.Handle
    [CAATVCastWindow]::ShowWindowAsync($h, 9) | Out-Null
    $moved = [CAATVCastWindow]::MoveWindow($h, $targetX, $targetY, $targetWidth, $targetHeight, $true)
    [CAATVCastWindow]::ShowWindowAsync($h, 3) | Out-Null
    $top = [CAATVCastWindow]::SetWindowPos($h, [IntPtr](-1), $targetX, $targetY, $targetWidth, $targetHeight, 0x0040)
    [CAATVCastWindow]::BringWindowToTop($h) | Out-Null
    $focusRequested = [CAATVCastWindow]::SetForegroundWindow($h)
    Start-Sleep -Milliseconds 80
    $foreground = [CAATVCastWindow]::GetForegroundWindow()
    $isForeground = $foreground -eq $h
    $topmost = (([CAATVCastWindow]::GetWindowLong($h, -20) -band 0x00000008) -ne 0)
    $rect = New-Object 'CAATVCastWindow+RECT'
    $rectOK = [CAATVCastWindow]::GetWindowRect($h, [ref]$rect)
    $centerX = [int](($rect.Left + $rect.Right) / 2)
    $centerY = [int](($rect.Top + $rect.Bottom) / 2)
    $inside = $centerX -ge $targetX -and $centerX -lt ($targetX + $targetWidth) -and $centerY -ge $targetY -and $centerY -lt ($targetY + $targetHeight)
    $intersectionWidth = [Math]::Max(0, [Math]::Min($rect.Right, $targetX + $targetWidth) - [Math]::Max($rect.Left, $targetX))
    $intersectionHeight = [Math]::Max(0, [Math]::Min($rect.Bottom, $targetY + $targetHeight) - [Math]::Max($rect.Top, $targetY))
    $displayCoverage = ([double]$intersectionWidth * [double]$intersectionHeight) / [Math]::Max(1, [double]$targetWidth * [double]$targetHeight)
    $windowCoverage = ([double]$intersectionWidth * [double]$intersectionHeight) / [Math]::Max(1, [double]($rect.Right - $rect.Left) * [double]($rect.Bottom - $rect.Top))
    $visible = [CAATVCastWindow]::IsWindowVisible($h)
    $geometryPass = $moved -and $top -and $rectOK -and $visible -and $inside -and $displayCoverage -ge 0.90 -and $windowCoverage -ge 0.90
    if ($geometryPass -and ($isForeground -or $topmost)) {
      Write-Output ('CAATV_CAST_RECEIVER_IDENTITY=' + [string]$p.Id + ',' + [string]($h.ToInt64()))
      exit 0
    }
    if ($geometryPass -and ((-not $focusRequested) -or (-not ($isForeground -or $topmost)))) { $focusFailureObserved = $true }
    $result = 2
  }
  Start-Sleep -Milliseconds 120
} while ([DateTime]::UtcNow -lt $deadline)
if ($focusFailureObserved) { exit 5 }
exit $result`, profilePrelude, display.X, display.Y, display.Width, display.Height, castReceiverAmbiguousWindowExit)
	commandCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.CombinedOutput()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			switch exitErr.ExitCode() {
			case castReceiverAmbiguousWindowExit:
				return errors.New("present cast receiver: exact profile 存在多个可见投屏窗口，目标有歧义")
			case 5:
				return errors.New("present cast receiver: 专用媒体投屏窗口既未取得 Windows 前台焦点也未保持置顶")
			}
		}
		return fmt.Errorf("present cast receiver: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	identity, err := parseCastReceiverWindowIdentity(string(output))
	if err != nil {
		return fmt.Errorf("present cast receiver: %w", err)
	}
	created, err := processCreationToken(identity.pid)
	if err != nil {
		return fmt.Errorf("present cast receiver: 无法绑定进程创建标识：%w", err)
	}
	w.castReceiverProcessPID.Store(identity.pid)
	w.castReceiverProcessCreated.Store(created)
	w.castReceiverWindowHWND.Store(identity.hwnd)
	return nil
}

func (w *WindowsExecutor) clearCastReceiverPresentationIdentity() {
	w.castReceiverProcessPID.Store(0)
	w.castReceiverProcessCreated.Store(0)
	w.castReceiverWindowHWND.Store(0)
}

// VerifyCastReceiverPresentation performs a read-only health check against the
// exact PID creation token and HWND captured by PresentCastReceiver.
func (w *WindowsExecutor) VerifyCastReceiverPresentation(ctx context.Context, displayID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	pid := w.castReceiverProcessPID.Load()
	created := w.castReceiverProcessCreated.Load()
	hwnd := uintptr(w.castReceiverWindowHWND.Load())
	if pid == 0 || created == 0 || hwnd == 0 {
		return errors.New("媒体投屏窗口身份未绑定")
	}
	if err := verifyCastPresentationWindowIdentity(hwnd, pid, created, "媒体投屏"); err != nil {
		return err
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		return errors.New("媒体投屏窗口已最小化")
	}
	display, ok := w.castReceiverPresentationDisplay(ctx, displayID)
	if !ok {
		return errors.New("媒体投屏目标显示器已失效")
	}
	rect, err := windowRect(hwnd)
	if err != nil {
		return fmt.Errorf("读取媒体投屏窗口边界：%w", err)
	}
	if !castPresentationRectCoversDisplay(rect, display) {
		return errors.New("媒体投屏窗口已离开目标显示器或覆盖不足 90%")
	}
	foreground, _, _ := procGetForegroundWindow.Call()
	topmost, _, _ := procGetWindowLong.Call(hwnd, ^uintptr(19)) // GWL_EXSTYLE (-20)
	if foreground != hwnd && int32(topmost)&0x00000008 == 0 {
		return errors.New("媒体投屏窗口既非 Windows 前台也未保持置顶")
	}
	return nil
}

// VerifyCastExternalPresentation performs the equivalent read-only check for
// the exact page HWND protected by the remote-input guard.
func (w *WindowsExecutor) VerifyCastExternalPresentation(ctx context.Context, displayID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	w.castPageInputMu.Lock()
	defer w.castPageInputMu.Unlock()
	if castPageInputState(w.castPageInputState.Load()) != castPageInputActive || w.castPageRebindRequired.Load() {
		return errors.New("网页投屏窗口身份未绑定或需要重新绑定")
	}
	pid := w.castPageProcessPID.Load()
	created := w.castPageProcessCreated.Load()
	hwnd := uintptr(w.castPageWindowHWND.Load())
	if err := verifyCastPresentationWindowIdentity(hwnd, pid, created, "网页投屏"); err != nil {
		return err
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		return errors.New("网页投屏窗口已最小化")
	}
	display, ok := w.castReceiverPresentationDisplay(ctx, displayID)
	if !ok {
		return errors.New("网页投屏目标显示器已失效")
	}
	rect, err := windowRect(hwnd)
	if err != nil {
		return fmt.Errorf("读取网页投屏窗口边界：%w", err)
	}
	if !castPresentationRectCoversDisplay(rect, display) {
		return errors.New("网页投屏窗口已离开目标显示器或覆盖不足 90%")
	}
	foreground, _, _ := procGetForegroundWindow.Call()
	if foreground != hwnd {
		return errors.New("网页投屏窗口已失去 Windows 前台焦点")
	}
	return nil
}

func verifyCastPresentationWindowIdentity(hwnd uintptr, pid uint32, created uint64, label string) error {
	if hwnd == 0 || pid == 0 || created == 0 {
		return fmt.Errorf("%s窗口身份不完整", label)
	}
	if valid, _, _ := procIsWindow.Call(hwnd); valid == 0 {
		return fmt.Errorf("%s窗口句柄已失效", label)
	}
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
		return fmt.Errorf("%s窗口当前不可见", label)
	}
	root, _, _ := procGetAncestor.Call(hwnd, uintptr(getAncestorRoot))
	if root != hwnd {
		return fmt.Errorf("%s窗口不再是已绑定的顶层窗口", label)
	}
	var actualPID uint32
	procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&actualPID)))
	if actualPID != pid || !processCreationMatches(pid, created) {
		return fmt.Errorf("%s窗口进程身份已变化", label)
	}
	return nil
}

func castPresentationRectCoversDisplay(rect monitorRect, display DisplayInfo) bool {
	windowWidth := int(rect.Right - rect.Left)
	windowHeight := int(rect.Bottom - rect.Top)
	if windowWidth <= 0 || windowHeight <= 0 || display.Width <= 0 || display.Height <= 0 {
		return false
	}
	centerX := int(rect.Left) + windowWidth/2
	centerY := int(rect.Top) + windowHeight/2
	if !pointInsideDisplay(centerX, centerY, display) {
		return false
	}
	intersection := rectDisplayIntersectionArea(rect, display)
	displayArea := int64(display.Width) * int64(display.Height)
	windowArea := int64(windowWidth) * int64(windowHeight)
	intersectionArea := int64(intersection)
	return intersectionArea*100 >= displayArea*90 && intersectionArea*100 >= windowArea*90
}

// CloseCastReceiver closes only Chromium processes using CAATV's dedicated
// receiver profile. Regular Chrome / Edge windows use another profile and are
// never matched by this cleanup.
func (w *WindowsExecutor) CloseCastReceiver(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	browsers := findChromiumBrowsers()
	if len(browsers) == 0 {
		w.clearCastReceiverPresentationIdentity()
		return nil
	}
	profileDir := filepath.Join(os.TempDir(), "caatv-cast-receiver")
	script := castChromiumProfileClosePowerShell(profileDir, browsers)
	commandCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("close cast receiver: %w", err)
	}
	w.clearCastReceiverPresentationIdentity()
	return nil
}

func (w *WindowsExecutor) CleanupStaleCastProfiles(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(findChromiumBrowsers()) == 0 {
		w.castPageInputMu.Lock()
		w.clearCastPageInputIdentity(castPageInputInactive)
		w.castPageInputMu.Unlock()
		return nil
	}
	var cleanupError error
	if err := w.CloseCastReceiver(ctx); err != nil {
		cleanupError = errors.Join(cleanupError, fmt.Errorf("startup receiver profile cleanup: %w", err))
	}
	if err := w.CloseCastExternal(ctx); err != nil {
		cleanupError = errors.Join(cleanupError, fmt.Errorf("startup page profile cleanup: %w", err))
	}
	return cleanupError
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
	w.castPageInputMu.Lock()
	w.castPageInputState.Store(int32(castPageInputActive))
	if err := cmd.Start(); err != nil {
		w.clearCastPageInputIdentity(castPageInputInactive)
		w.castPageInputMu.Unlock()
		return fmt.Errorf("launch cast page: %w", err)
	}
	pid := uint32(cmd.Process.Pid)
	_ = cmd.Process.Release()
	w.markCastPageInputActive(pid)
	w.castPageInputMu.Unlock()
	return w.PresentCastExternal(ctx, displayID)
}

func (w *WindowsExecutor) PresentCastExternal(ctx context.Context, displayID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	w.castPageInputMu.Lock()
	defer w.castPageInputMu.Unlock()
	w.castPageInputState.Store(int32(castPageInputActive))
	// PresentCastExternal is the only explicit page rebind path. Drop any old
	// handle before attempting it so a failed presentation cannot keep accepting
	// input for a window that no longer represents the requested cast target.
	w.castPageWindowHWND.Store(0)
	w.castPageRebindRequired.Store(true)
	display, ok := w.castReceiverPresentationDisplay(ctx, displayID)
	if !ok {
		return errors.New("找不到网页投屏显示器")
	}
	browsers := findChromiumBrowsers()
	if len(browsers) == 0 {
		return errors.New("找不到可核对网页投屏身份的 Chromium 浏览器")
	}
	profileDir := filepath.Join(os.TempDir(), "caatv-cast-page")
	profilePrelude := castChromiumProfilePowerShellPrelude(profileDir, browsers, castPageProfileQueryExit)
	script := fmt.Sprintf(`Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class CAATVCastPageWindow {
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
  [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr hWnd, int nCmdShow);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr hWnd, int x, int y, int width, int height, bool repaint);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hWnd, IntPtr after, int x, int y, int width, int height, uint flags);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hWnd, out RECT rect);
  [DllImport("user32.dll")] public static extern IntPtr SetThreadDpiAwarenessContext(IntPtr value);
  [DllImport("user32.dll")] public static extern void keybd_event(byte virtualKey, byte scanCode, uint flags, UIntPtr extraInfo);
  public static void UnlockForeground() {
    keybd_event(0x12, 0, 0, UIntPtr.Zero);
    keybd_event(0x12, 0, 0x0002, UIntPtr.Zero);
  }
}
'@
try {
  if ([CAATVCastPageWindow]::SetThreadDpiAwarenessContext([IntPtr](-4)) -eq [IntPtr]::Zero) { exit 3 }
} catch { exit 3 }
%s
$targetX = %d
$targetY = %d
$targetWidth = %d
$targetHeight = %d
$result = 1
$focusFailureObserved = $false
$deadline = [DateTime]::UtcNow.AddSeconds(5)
do {
  $windowProcesses = @(@(Get-CAATVProfileProcesses) | ForEach-Object { Get-Process -Id $_.ProcessId -ErrorAction SilentlyContinue } | Where-Object { $_.MainWindowHandle -ne 0 -and [CAATVCastPageWindow]::IsWindowVisible($_.MainWindowHandle) })
  if ($windowProcesses.Count -gt 1) {
    Write-Output ('CAATV_CAST_PAGE_AMBIGUOUS_PROCESS_COUNT=' + [string]$windowProcesses.Count)
    exit %d
  }
  if ($windowProcesses.Count -eq 1) {
    $p = $windowProcesses[0]
    $h = $p.MainWindowHandle
    [CAATVCastPageWindow]::ShowWindowAsync($h, 9) | Out-Null
    $moved = [CAATVCastPageWindow]::MoveWindow($h, $targetX, $targetY, $targetWidth, $targetHeight, $true)
    [CAATVCastPageWindow]::ShowWindowAsync($h, 3) | Out-Null
    $top = [CAATVCastPageWindow]::SetWindowPos($h, [IntPtr](-1), $targetX, $targetY, $targetWidth, $targetHeight, 0x0040)
    $untop = [CAATVCastPageWindow]::SetWindowPos($h, [IntPtr](-2), $targetX, $targetY, $targetWidth, $targetHeight, 0x0040)
    [CAATVCastPageWindow]::BringWindowToTop($h) | Out-Null
    $focusRequested = [CAATVCastPageWindow]::SetForegroundWindow($h)
    if ((-not $focusRequested) -or ([CAATVCastPageWindow]::GetForegroundWindow() -ne $h)) {
      [CAATVCastPageWindow]::UnlockForeground()
      $focusRequested = [CAATVCastPageWindow]::SetForegroundWindow($h)
    }
    Start-Sleep -Milliseconds 80
    $foreground = [CAATVCastPageWindow]::GetForegroundWindow()
    $isForeground = $foreground -eq $h
    $rect = New-Object 'CAATVCastPageWindow+RECT'
    $rectOK = [CAATVCastPageWindow]::GetWindowRect($h, [ref]$rect)
    $centerX = [int](($rect.Left + $rect.Right) / 2)
    $centerY = [int](($rect.Top + $rect.Bottom) / 2)
    $inside = $centerX -ge $targetX -and $centerX -lt ($targetX + $targetWidth) -and $centerY -ge $targetY -and $centerY -lt ($targetY + $targetHeight)
    $intersectionWidth = [Math]::Max(0, [Math]::Min($rect.Right, $targetX + $targetWidth) - [Math]::Max($rect.Left, $targetX))
    $intersectionHeight = [Math]::Max(0, [Math]::Min($rect.Bottom, $targetY + $targetHeight) - [Math]::Max($rect.Top, $targetY))
    $displayCoverage = ([double]$intersectionWidth * [double]$intersectionHeight) / [Math]::Max(1, [double]$targetWidth * [double]$targetHeight)
    $windowCoverage = ([double]$intersectionWidth * [double]$intersectionHeight) / [Math]::Max(1, [double]($rect.Right - $rect.Left) * [double]($rect.Bottom - $rect.Top))
    $visible = [CAATVCastPageWindow]::IsWindowVisible($h)
    $geometryPass = $moved -and $top -and $untop -and $rectOK -and $visible -and $inside -and $displayCoverage -ge 0.90 -and $windowCoverage -ge 0.90
    if ($geometryPass -and $isForeground) {
      Write-Output ('CAATV_CAST_PAGE_PID=' + [string]$p.Id)
      exit 0
    }
    if ($geometryPass -and ((-not $focusRequested) -or (-not $isForeground))) { $focusFailureObserved = $true }
    $result = 2
  }
  Start-Sleep -Milliseconds 120
} while ([DateTime]::UtcNow -lt $deadline)
if ($focusFailureObserved) { exit 5 }
exit $result`, profilePrelude, display.X, display.Y, display.Width, display.Height, castPageProfileAmbiguousProcessExit)
	commandCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.CombinedOutput()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			switch exitErr.ExitCode() {
			case castPageProfileAmbiguousProcessExit:
				return errors.New("present cast page: exact profile 存在多个具有可见顶层窗口的浏览器进程，目标有歧义；已拒绝输入，请显式执行 rebind_page")
			case 5:
				return errors.New("present cast page: 专用网页投屏窗口未取得 Windows 前台焦点")
			}
		}
		return fmt.Errorf("present cast page: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	pid, err := parseCastPageProfilePID(string(output))
	if err != nil {
		return fmt.Errorf("present cast page: %w", err)
	}
	if err := w.rememberCastPageProcess(pid); err != nil {
		return fmt.Errorf("present cast page: 无法核对专用窗口进程身份：%w", err)
	}
	created := w.castPageProcessCreated.Load()
	if _, err := w.bindUniqueCastPageInputWindow(pid, created); err != nil {
		return fmt.Errorf("present cast page: %w", err)
	}
	return nil
}

func (w *WindowsExecutor) CloseCastExternal(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	w.castPageInputMu.Lock()
	defer w.castPageInputMu.Unlock()
	// Keep the guard active while cleanup is in flight. If cleanup fails, the
	// residual profile remains guarded and input cannot fall through to another
	// foreground application.
	w.castPageInputState.Store(int32(castPageInputActive))
	browsers := findChromiumBrowsers()
	if len(browsers) == 0 {
		return errors.New("找不到可核对残留网页投屏进程身份的 Chromium 浏览器")
	}
	profileDir := filepath.Join(os.TempDir(), "caatv-cast-page")
	script := castChromiumProfileClosePowerShell(profileDir, browsers)
	commandCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("close cast page: %w", err)
	}
	w.clearCastPageInputIdentity(castPageInputInactive)
	return nil
}

func (w *WindowsExecutor) withCastPageInputFocus(ctx context.Context, inject func() error) error {
	return w.withCastPageInputTarget(ctx, func(_ castPageInputTarget) error {
		return inject()
	})
}

func (w *WindowsExecutor) withCastPageInputTarget(ctx context.Context, inject func(castPageInputTarget) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	w.castPageInputMu.Lock()
	defer w.castPageInputMu.Unlock()

	hwnd, pid, created, required, err := w.resolveCastPageInputWindow(ctx)
	if err != nil {
		return err
	}
	if !required {
		return inject(castPageInputTarget{})
	}
	if err := w.focusCastPageInputWindow(ctx, hwnd, pid, created); err != nil {
		return err
	}
	// Keep the focus-to-injection gap as small as possible and reject the event
	// if another application stole focus after SetForegroundWindow returned.
	if err := w.verifyCastPageInputWindow(hwnd, pid, created); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return inject(castPageInputTarget{
		hwnd:     hwnd,
		pid:      pid,
		created:  created,
		required: true,
	})
}

func (w *WindowsExecutor) resolveCastPageInputWindow(ctx context.Context) (uintptr, uint32, uint64, bool, error) {
	state := castPageInputState(w.castPageInputState.Load())
	if state == castPageInputInactive {
		return 0, 0, 0, false, nil
	}
	if w.castPageRebindRequired.Load() {
		return 0, 0, 0, true, errors.New("网页投屏窗口需要重新绑定；已拒绝输入，请显式执行 rebind_page")
	}

	pid := w.castPageProcessPID.Load()
	created := w.castPageProcessCreated.Load()
	hwnd := uintptr(w.castPageWindowHWND.Load())
	if hwnd != 0 {
		if err := w.verifyCastPageWindowIdentity(hwnd, pid, created); err != nil {
			return 0, 0, 0, true, w.requireCastPageRebind("已绑定的网页投屏窗口已失效", err)
		}
		return hwnd, pid, created, true, nil
	}
	if pid != 0 && created != 0 && processCreationMatches(pid, created) {
		boundHWND, bindErr := w.bindUniqueCastPageInputWindow(pid, created)
		if bindErr != nil {
			return 0, 0, 0, true, bindErr
		}
		return boundHWND, pid, created, true, nil
	}

	resolvedPID, required, err := w.queryCastPageProfilePID(ctx, state)
	if err != nil || !required {
		return 0, 0, 0, required, err
	}
	if err := w.rememberCastPageProcess(resolvedPID); err != nil {
		return 0, 0, 0, true, fmt.Errorf("无法核对网页投屏专用进程身份；已拒绝输入：%w", err)
	}
	pid = w.castPageProcessPID.Load()
	created = w.castPageProcessCreated.Load()
	boundHWND, bindErr := w.bindUniqueCastPageInputWindow(pid, created)
	if bindErr != nil {
		return 0, 0, 0, true, bindErr
	}
	return boundHWND, pid, created, true, nil
}

func (w *WindowsExecutor) bindUniqueCastPageInputWindow(pid uint32, created uint64) (uintptr, error) {
	if pid == 0 || created == 0 || !processCreationMatches(pid, created) {
		return 0, w.requireCastPageRebind("网页投屏专用进程身份无效", nil)
	}
	hwnd, err := uniqueVisibleWindowForProcess(pid)
	if err != nil {
		return 0, w.requireCastPageRebind("无法唯一绑定网页投屏专用窗口", err)
	}
	if err := w.verifyCastPageWindowIdentity(hwnd, pid, created); err != nil {
		return 0, w.requireCastPageRebind("网页投屏专用窗口身份在绑定前已变化", err)
	}
	w.castPageWindowHWND.Store(uint64(hwnd))
	w.castPageRebindRequired.Store(false)
	return hwnd, nil
}

func (w *WindowsExecutor) requireCastPageRebind(reason string, err error) error {
	w.castPageRebindRequired.Store(true)
	message := reason + "；已拒绝输入，请显式执行 rebind_page"
	if err == nil {
		return errors.New(message)
	}
	return fmt.Errorf("%s：%w", message, err)
}

func (w *WindowsExecutor) queryCastPageProfilePID(ctx context.Context, current castPageInputState) (uint32, bool, error) {
	browsers := findChromiumBrowsers()
	if len(browsers) == 0 {
		failure := classifyCastPageProfileFailure(current, castPageProfileNotRunningExit, "找不到受支持的 Chromium 浏览器")
		if failure.state == castPageInputInactive {
			w.clearCastPageInputIdentity(castPageInputInactive)
		}
		return 0, failure.required, failure.err
	}
	profileDir := filepath.Join(os.TempDir(), "caatv-cast-page")
	profilePrelude := castChromiumProfilePowerShellPrelude(profileDir, browsers, castPageProfileQueryExit)
	script := fmt.Sprintf(`Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class CAATVCastPageProfileWindow {
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hWnd);
}
'@; %s; $matches = @(Get-CAATVProfileProcesses); if ($matches.Count -eq 0) { exit %d }; $windowProcesses = @($matches | ForEach-Object { Get-Process -Id $_.ProcessId -ErrorAction SilentlyContinue } | Where-Object { $_.MainWindowHandle -ne 0 -and [CAATVCastPageProfileWindow]::IsWindowVisible($_.MainWindowHandle) }); if ($windowProcesses.Count -eq 0) { exit %d }; if ($windowProcesses.Count -ne 1) { Write-Output ('CAATV_CAST_PAGE_AMBIGUOUS_PROCESS_COUNT=' + [string]$windowProcesses.Count); exit %d }; $p = $windowProcesses[0]; Write-Output ('%s' + [string]$p.Id); exit 0`, profilePrelude, castPageProfileNotRunningExit, castPageWindowMissingExit, castPageProfileAmbiguousProcessExit, castPageProfilePIDMarker)
	commandCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.CombinedOutput()
	if err == nil {
		pid, parseErr := parseCastPageProfilePID(string(output))
		if parseErr != nil {
			w.castPageInputState.Store(int32(castPageInputActive))
			return 0, true, fmt.Errorf("%w；已拒绝输入", parseErr)
		}
		w.castPageInputState.Store(int32(castPageInputActive))
		return pid, true, nil
	}
	if commandCtx.Err() != nil {
		return 0, true, fmt.Errorf("核对网页投屏专用窗口超时；已拒绝输入：%w", commandCtx.Err())
	}
	exitCode := -1
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	}
	if exitCode == castPageProfileAmbiguousProcessExit {
		w.castPageInputState.Store(int32(castPageInputActive))
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			return 0, true, w.requireCastPageRebind("exact profile 存在多个具有可见顶层窗口的浏览器进程，目标有歧义", nil)
		}
		return 0, true, w.requireCastPageRebind("exact profile 存在多个具有可见顶层窗口的浏览器进程，目标有歧义", errors.New(detail))
	}
	result := classifyCastPageProfileFailure(current, exitCode, string(output))
	if result.state == castPageInputInactive {
		w.clearCastPageInputIdentity(castPageInputInactive)
	} else {
		w.castPageInputState.Store(int32(result.state))
	}
	return 0, result.required, result.err
}

func (w *WindowsExecutor) focusCastPageInputWindow(ctx context.Context, hwnd uintptr, pid uint32, created uint64) error {
	if err := w.verifyCastPageWindowIdentity(hwnd, pid, created); err != nil {
		return w.requireCastPageRebind("已绑定的网页投屏窗口已失效", err)
	}
	foreground, _, _ := procGetForegroundWindow.Call()
	if foreground == hwnd {
		return nil
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, uintptr(showWindowRestore))
	}

	focusAccepted := false
	for attempt := 0; attempt < 3; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		procBringWindowToTop.Call(hwnd)
		accepted, _, _ := procSetForegroundWindow.Call(hwnd)
		focusAccepted = focusAccepted || accepted != 0
		if accepted != 0 {
			time.Sleep(12 * time.Millisecond)
			if err := w.verifyCastPageInputWindow(hwnd, pid, created); err == nil {
				return nil
			}
		}
		if attempt == 0 {
			if err := w.verifyCastPageWindowIdentity(hwnd, pid, created); err != nil {
				return w.requireCastPageRebind("已绑定的网页投屏窗口已失效", err)
			}
			// Windows may reject a foreground request that originates from a phone
			// because the sidecar has no recent local input. Tao/WebView uses the same
			// bounded Alt pulse before retrying; exact HWND verification below remains
			// mandatory, so the pulse cannot redirect input to another application.
			tapVirtualKey(virtualKeyMenu)
		}
	}
	if !focusAccepted {
		return errors.New("Windows 拒绝聚焦网页投屏专用窗口；已拒绝输入以防误操作其他窗口")
	}
	foreground, _, _ = procGetForegroundWindow.Call()
	return fmt.Errorf("网页投屏专用窗口未保持前台焦点（目标 HWND=%d，当前 HWND=%d）；已拒绝输入", hwnd, foreground)
}

func (w *WindowsExecutor) verifyCastPageInputWindow(hwnd uintptr, pid uint32, created uint64) error {
	if err := w.verifyCastPageWindowIdentity(hwnd, pid, created); err != nil {
		return w.requireCastPageRebind("已绑定的网页投屏窗口已失效", err)
	}
	foreground, _, _ := procGetForegroundWindow.Call()
	if foreground != hwnd {
		return fmt.Errorf("网页投屏专用窗口已失去前台焦点（目标 HWND=%d，当前 HWND=%d）；已拒绝输入", hwnd, foreground)
	}
	return nil
}

func (w *WindowsExecutor) verifyCastPagePointerTarget(target castPageInputTarget) error {
	if !target.required {
		return nil
	}
	if err := w.verifyCastPageInputWindow(target.hwnd, target.pid, target.created); err != nil {
		return err
	}
	pos, err := currentPointer()
	if err != nil {
		return fmt.Errorf("读取鼠标位置失败；已拒绝输入：%w", err)
	}
	rect, err := castPageInputClientBounds(target.hwnd)
	if err != nil {
		return fmt.Errorf("读取网页投屏专用窗口边界失败；已拒绝输入：%w", err)
	}
	if pos.X < rect.Left || pos.X >= rect.Right || pos.Y < rect.Top || pos.Y >= rect.Bottom {
		return fmt.Errorf("鼠标不在网页投屏专用窗口内（%d,%d）；已拒绝点击或滚动", pos.X, pos.Y)
	}
	hit := windowFromScreenPoint(pos)
	if hit == 0 {
		return errors.New("无法确认鼠标下方窗口；已拒绝点击或滚动")
	}
	root, _, _ := procGetAncestor.Call(hit, uintptr(getAncestorRoot))
	if root == 0 {
		root = hit
	}
	if root != target.hwnd {
		return fmt.Errorf("鼠标下方不是网页投屏专用窗口（目标 HWND=%d，命中 HWND=%d，根 HWND=%d）；已拒绝点击或滚动", target.hwnd, hit, root)
	}
	var rootPID uint32
	procGetWindowThreadPID.Call(root, uintptr(unsafe.Pointer(&rootPID)))
	if rootPID != target.pid || !processCreationMatches(rootPID, target.created) {
		return fmt.Errorf("鼠标命中的网页投屏窗口进程身份已变化（期望 PID=%d，实际 PID=%d）；已拒绝输入", target.pid, rootPID)
	}
	// WindowFromPoint and identity checks take several syscalls. Re-check the
	// foreground HWND last so a focus steal during hit-testing still fails closed.
	return w.verifyCastPageInputWindow(target.hwnd, target.pid, target.created)
}

func (w *WindowsExecutor) ensureCastPagePointerTarget(target castPageInputTarget, reposition bool) error {
	if err := w.verifyCastPagePointerTarget(target); err == nil {
		return nil
	} else if !reposition {
		return err
	}

	// Releasing a held global button is safer than leaving Windows in a stuck
	// drag. If the exact page HWND remains foreground, move to the center of its
	// client area, verify the hit again, and release there.
	if err := w.verifyCastPageInputWindow(target.hwnd, target.pid, target.created); err != nil {
		return err
	}
	rect, err := castPageInputClientBounds(target.hwnd)
	if err != nil {
		return err
	}
	x := int32((int64(rect.Left) + int64(rect.Right) - 1) / 2)
	y := int32((int64(rect.Top) + int64(rect.Bottom) - 1) / 2)
	result, _, callErr := procSetCursor.Call(uintptr(x), uintptr(y))
	if result == 0 {
		return fmt.Errorf("将鼠标安全移回网页投屏专用窗口失败：%w", callErr)
	}
	if err := w.verifyCastPagePointerTarget(target); err != nil {
		return fmt.Errorf("鼠标未能安全回到网页投屏专用窗口；已拒绝输入：%w", err)
	}
	return nil
}

func castPageInputClientBounds(hwnd uintptr) (monitorRect, error) {
	if hwnd == 0 {
		return monitorRect{}, errors.New("网页投屏专用窗口句柄为空；已拒绝输入")
	}
	var client monitorRect
	result, _, callErr := procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	if result == 0 {
		return monitorRect{}, fmt.Errorf("读取网页投屏专用窗口客户区失败：%w", callErr)
	}
	topLeft := point{X: client.Left, Y: client.Top}
	bottomRight := point{X: client.Right, Y: client.Bottom}
	result, _, callErr = procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&topLeft)))
	if result == 0 {
		return monitorRect{}, fmt.Errorf("换算网页投屏专用窗口左上角失败：%w", callErr)
	}
	result, _, callErr = procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&bottomRight)))
	if result == 0 {
		return monitorRect{}, fmt.Errorf("换算网页投屏专用窗口右下角失败：%w", callErr)
	}
	bounds := monitorRect{
		Left:   topLeft.X,
		Top:    topLeft.Y,
		Right:  bottomRight.X,
		Bottom: bottomRight.Y,
	}
	if bounds.Right <= bounds.Left || bounds.Bottom <= bounds.Top {
		return monitorRect{}, errors.New("网页投屏专用窗口客户区为空；已拒绝输入")
	}
	return bounds, nil
}

func (w *WindowsExecutor) verifyCastPageWindowIdentity(hwnd uintptr, pid uint32, created uint64) error {
	if hwnd == 0 || pid == 0 || created == 0 {
		return errors.New("网页投屏专用窗口身份不完整；已拒绝输入")
	}
	if valid, _, _ := procIsWindow.Call(hwnd); valid == 0 {
		return errors.New("网页投屏专用窗口句柄已失效；已拒绝输入")
	}
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
		return errors.New("网页投屏专用窗口当前不可见；已拒绝输入")
	}
	root, _, _ := procGetAncestor.Call(hwnd, uintptr(getAncestorRoot))
	if root != hwnd {
		return errors.New("网页投屏专用窗口不再是已绑定的顶层窗口；已拒绝输入")
	}
	var actualPID uint32
	procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&actualPID)))
	if actualPID != pid {
		return fmt.Errorf("网页投屏专用窗口进程已变化（期望 PID=%d，实际 PID=%d）；已拒绝输入", pid, actualPID)
	}
	if !processCreationMatches(pid, created) {
		return errors.New("网页投屏专用进程身份已变化；已拒绝输入")
	}
	return nil
}

func (w *WindowsExecutor) markCastPageInputActive(pid uint32) {
	// Opening a profile process alone is not enough to authorize input. Keep the
	// guard closed until PresentCastExternal has focused and uniquely bound its
	// top-level window.
	w.castPageRebindRequired.Store(true)
	if pid != 0 {
		if err := w.rememberCastPageProcess(pid); err == nil {
			return
		}
	}
	w.castPageProcessPID.Store(0)
	w.castPageProcessCreated.Store(0)
	w.castPageWindowHWND.Store(0)
	w.castPageInputState.Store(int32(castPageInputActive))
}

func (w *WindowsExecutor) rememberCastPageProcess(pid uint32) error {
	w.castPageWindowHWND.Store(0)
	w.castPageProcessPID.Store(0)
	w.castPageProcessCreated.Store(0)
	created, err := processCreationToken(pid)
	if err != nil {
		return err
	}
	w.castPageProcessCreated.Store(created)
	w.castPageProcessPID.Store(pid)
	w.castPageInputState.Store(int32(castPageInputActive))
	return nil
}

func (w *WindowsExecutor) clearCastPageInputIdentity(state castPageInputState) {
	w.castPageProcessPID.Store(0)
	w.castPageProcessCreated.Store(0)
	w.castPageWindowHWND.Store(0)
	w.castPageRebindRequired.Store(false)
	w.castPageInputState.Store(int32(state))
}

func uniqueVisibleWindowForProcess(pid uint32) (uintptr, error) {
	if pid == 0 {
		return 0, errors.New("进程标识为空")
	}
	var visibleWindows []uintptr
	callback := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
			return 1
		}
		var windowPID uint32
		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&windowPID)))
		if windowPID != pid {
			return 1
		}
		visibleWindows = append(visibleWindows, hwnd)
		return 1
	})
	result, _, callErr := procEnumWindows.Call(callback, 0)
	if result == 0 && callErr != syscall.Errno(0) {
		return 0, fmt.Errorf("枚举窗口失败: %w", callErr)
	}
	if len(visibleWindows) == 0 {
		return 0, fmt.Errorf("PID %d 没有可见顶层窗口", pid)
	}
	if len(visibleWindows) != 1 {
		return 0, fmt.Errorf("PID %d 存在 %d 个可见顶层窗口，目标有歧义", pid, len(visibleWindows))
	}
	return visibleWindows[0], nil
}

func windowFromScreenPoint(pos point) uintptr {
	if unsafe.Sizeof(uintptr(0)) == 8 {
		packed := uint64(uint32(pos.X)) | uint64(uint32(pos.Y))<<32
		hwnd, _, _ := procWindowFromPoint.Call(uintptr(packed))
		return hwnd
	}
	hwnd, _, _ := procWindowFromPoint.Call(uintptr(uint32(pos.X)), uintptr(uint32(pos.Y)))
	return hwnd
}

func processCreationMatches(pid uint32, expected uint64) bool {
	if pid == 0 || expected == 0 {
		return false
	}
	actual, err := processCreationToken(pid)
	return err == nil && actual == expected
}

func processCreationToken(pid uint32) (uint64, error) {
	handle, _, callErr := procOpenProcess.Call(
		uintptr(processQueryLimitedInformation),
		0,
		uintptr(pid),
	)
	if handle == 0 {
		return 0, fmt.Errorf("open process %d: %w", pid, callErr)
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
		return 0, fmt.Errorf("read process %d creation time: %w", pid, callErr)
	}
	token := uint64(created.HighDateTime)<<32 | uint64(created.LowDateTime)
	if token == 0 {
		return 0, fmt.Errorf("process %d creation time is empty", pid)
	}
	return token, nil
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
	browsers := findChromiumBrowsers()
	if len(browsers) == 0 {
		return ""
	}
	return browsers[0]
}

func findChromiumBrowsers() []string {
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
	browsers := make([]string, 0, len(candidates))
	seen := make(map[string]struct{})
	for _, suffix := range candidates {
		for _, root := range roots {
			path := filepath.Join(root, suffix)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				canonical := filepath.Clean(path)
				key := strings.ToLower(canonical)
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}
				browsers = append(browsers, canonical)
			}
		}
	}
	return browsers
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
	cmd := hiddenPowerShellCommandContext(ctx, script)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("set brightness: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (w *WindowsExecutor) setDisplayPower(power int32) error {
	result, _, err := procSendNotifyMessage.Call(
		uintptr(hwndBroadcast),
		uintptr(wmSysCommand),
		uintptr(scMonitorPower),
		uintptr(uint32(power)),
	)
	if result == 0 {
		if err == syscall.Errno(0) {
			return fmt.Errorf("display power message was not queued")
		}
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
	cmd := hiddenPowerShellCommandContext(ctx, script)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("identify display: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (w *WindowsExecutor) moveForegroundWindowToDisplay(ctx context.Context, target string) error {
	hwnd, _, callErr := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return fmt.Errorf("get foreground window: %w", callErr)
	}
	return w.moveWindowHandleToDisplay(ctx, hwnd, target)
}

func (w *WindowsExecutor) FocusWindow(ctx context.Context, window ForegroundWindowInfo) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	hwnd, err := findWindowHandle(window)
	if err != nil {
		return err
	}
	return focusWindowHandle(hwnd)
}

func (w *WindowsExecutor) MoveWindowToDisplay(ctx context.Context, window ForegroundWindowInfo, target string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	hwnd, err := findWindowHandle(window)
	if err != nil {
		return err
	}
	return w.moveWindowHandleToDisplay(ctx, hwnd, target)
}

func (w *WindowsExecutor) moveWindowHandleToDisplay(ctx context.Context, hwnd uintptr, target string) error {
	display, err := w.displayByID(ctx, target)
	if err != nil {
		return err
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

func findWindowHandle(window ForegroundWindowInfo) (uintptr, error) {
	if window.PID == 0 {
		return 0, errors.New("window PID is missing")
	}
	var best uintptr
	bestScore := -1
	callback := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		if visible == 0 {
			return 1
		}
		var pid uint32
		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != window.PID {
			return 1
		}
		title := windowTitle(hwnd)
		className := windowClassName(hwnd)
		score := 0
		if title != "" {
			score++
		}
		if window.Title != "" && title == window.Title {
			score += 4
		}
		if window.ClassName != "" && className == window.ClassName {
			score += 2
		}
		if score > bestScore {
			best = hwnd
			bestScore = score
		}
		return 1
	})
	result, _, enumErr := procEnumWindows.Call(callback, 0)
	if result == 0 {
		return 0, fmt.Errorf("enumerate windows: %w", enumErr)
	}
	if best == 0 {
		return 0, fmt.Errorf("window not found for PID %d", window.PID)
	}
	return best, nil
}

func focusWindowHandle(hwnd uintptr) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		_, _, _ = procShowWindow.Call(hwnd, uintptr(showWindowRestore))
	}
	foreground, _, _ := procGetForegroundWindow.Call()
	currentThread, _, _ := procGetCurrentThreadID.Call()
	foregroundThread, _, _ := procGetWindowThreadPID.Call(foreground, 0)
	if currentThread != 0 && foregroundThread != 0 && currentThread != foregroundThread {
		_, _, _ = procAttachThreadInput.Call(currentThread, foregroundThread, 1)
		defer procAttachThreadInput.Call(currentThread, foregroundThread, 0)
	}
	_, _, _ = procBringWindowToTop.Call(hwnd)
	result, _, focusErr := procSetForegroundWindow.Call(hwnd)
	if result == 0 {
		return fmt.Errorf("focus window: %w", focusErr)
	}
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
	displays, err := w.Displays(ctx)
	if err != nil {
		return DisplayInfo{}, err
	}
	return ResolveWindowsDisplayTarget(displays, target)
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
		var info monitorInfoEx
		info.CbSize = uint32(unsafe.Sizeof(info))
		result, _, _ := procGetMonitorInfo.Call(hmonitor, uintptr(unsafe.Pointer(&info)))
		if result == 0 {
			return 1
		}
		deviceName := utf16String(info.Device[:])
		if monitorMatchesDisplay(search.display, deviceName, info.Monitor) {
			search.handle = hmonitor
			return 0
		}
		return 1
	})
	result, _, callErr := procEnumDisplayMonitors.Call(
		0,
		0,
		callback,
		0,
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
	// SetCursorPos alone can be coalesced without generating an input event,
	// leaving some monitors asleep. Emit a reversible relative mouse event so
	// Windows and display drivers both observe user-style input.
	_, _, _ = procMouseEvent.Call(uintptr(mouseEventMove), 1, 0, 0, 0)
	_, _, _ = procMouseEvent.Call(uintptr(mouseEventMove), uintptr(^uint32(0)), 0, 0, 0)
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
