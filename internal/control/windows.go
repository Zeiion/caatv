//go:build windows

package control

import (
	"context"
	"fmt"
	"log"
	"math"
	"os/exec"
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
	procEnumDisplayDevices  = user32.NewProc("EnumDisplayDevicesW")
	procEnumDisplaySettings = user32.NewProc("EnumDisplaySettingsW")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procMoveWindow          = user32.NewProc("MoveWindow")
	procShowWindow          = user32.NewProc("ShowWindow")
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

func NewWindowsExecutor(logger *log.Logger) *WindowsExecutor {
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
	if strings.HasPrefix(action, "shutdown_schedule_") {
		seconds, err := strconv.Atoi(strings.TrimPrefix(action, "shutdown_schedule_"))
		if err != nil || seconds <= 0 {
			return fmt.Errorf("invalid shutdown schedule: %s", action)
		}
		_ = exec.CommandContext(ctx, "shutdown.exe", "/a").Run()
		cmd := exec.CommandContext(ctx, "shutdown.exe", "/s", "/t", strconv.Itoa(seconds))
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("schedule shutdown: %w (%s)", err, strings.TrimSpace(string(output)))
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

	if strings.HasPrefix(action, "display_identify_") {
		return w.identifyDisplay(ctx, strings.TrimPrefix(action, "display_identify_"))
	}
	if strings.HasPrefix(action, "window_move_display_") {
		return w.moveForegroundWindowToDisplay(ctx, strings.TrimPrefix(action, "window_move_display_"))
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
		cmd = exec.CommandContext(ctx, "rundll32.exe", "url.dll,FileProtocolHandler", launcher.Target)
	case "command":
		cmd = exec.CommandContext(ctx, launcher.Target)
	default:
		return fmt.Errorf("unsupported launcher kind: %s", launcher.Kind)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("launch %s: %w", launcher.Name, err)
	}
	return nil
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

func (w *WindowsExecutor) identifyDisplay(ctx context.Context, target string) error {
	display, err := w.displayByID(ctx, target)
	if err != nil {
		return err
	}
	label := fmt.Sprintf("E%d", display.Index)
	if display.Name != "" {
		label = fmt.Sprintf("%s  %s", label, escapePowerShellSingle(display.Name))
	}
	script := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms; Add-Type -AssemblyName System.Drawing; $f = New-Object Windows.Forms.Form; $f.FormBorderStyle = 'None'; $f.StartPosition = 'Manual'; $f.TopMost = $true; $f.BackColor = [Drawing.Color]::FromArgb(16, 22, 28); $f.Bounds = New-Object Drawing.Rectangle(%d, %d, %d, %d); $label = New-Object Windows.Forms.Label; $label.Dock = 'Fill'; $label.TextAlign = 'MiddleCenter'; $label.ForeColor = [Drawing.Color]::White; $label.BackColor = [Drawing.Color]::FromArgb(16, 22, 28); $label.Font = New-Object Drawing.Font('Segoe UI', 64, [Drawing.FontStyle]::Bold); $label.Text = '%s'; $f.Controls.Add($label); $timer = New-Object Windows.Forms.Timer; $timer.Interval = 1800; $timer.Add_Tick({ $timer.Stop(); $f.Close() }); $timer.Start(); [Windows.Forms.Application]::Run($f)`,
		display.X, display.Y, maxInt(display.Width, 640), maxInt(display.Height, 360), label)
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

func escapePowerShellSingle(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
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
