package app

import (
	"strconv"
	"strings"
	"time"
)

func (a *App) currentScheduledShutdown() ScheduledShutdownInfo {
	a.shutdownMu.Lock()
	defer a.shutdownMu.Unlock()

	if a.scheduledShutdown.Active && !a.scheduledShutdown.ShutdownAt.IsZero() && time.Now().After(a.scheduledShutdown.ShutdownAt) {
		a.scheduledShutdown = ScheduledShutdownInfo{}
	}
	return a.scheduledShutdown
}

func (a *App) recordSystemAction(action string) {
	if seconds, powerAction, ok := powerScheduleSeconds(action); ok {
		now := time.Now()
		a.shutdownMu.Lock()
		a.scheduledShutdown = ScheduledShutdownInfo{
			Active:      true,
			Action:      powerAction,
			Label:       scheduledPowerLabel(powerAction),
			Seconds:     seconds,
			ScheduledAt: now,
			ShutdownAt:  now.Add(time.Duration(seconds) * time.Second),
		}
		a.shutdownMu.Unlock()
		return
	}

	switch action {
	case "shutdown_cancel", "shutdown", "restart":
		a.shutdownMu.Lock()
		a.scheduledShutdown = ScheduledShutdownInfo{}
		a.shutdownMu.Unlock()
	}
}

func powerScheduleSeconds(action string) (int, string, bool) {
	powerAction := ""
	rawSeconds := ""
	switch {
	case strings.HasPrefix(action, "shutdown_schedule_"):
		powerAction = "shutdown"
		rawSeconds = strings.TrimPrefix(action, "shutdown_schedule_")
	case strings.HasPrefix(action, "restart_schedule_"):
		powerAction = "restart"
		rawSeconds = strings.TrimPrefix(action, "restart_schedule_")
	default:
		return 0, "", false
	}
	seconds, err := strconv.Atoi(rawSeconds)
	if err != nil || seconds <= 0 {
		return 0, "", false
	}
	return seconds, powerAction, true
}

func scheduledPowerLabel(action string) string {
	switch action {
	case "restart":
		return "重启"
	default:
		return "关机"
	}
}

func isDangerous(action string) bool {
	normalized := strings.ToLower(strings.TrimSpace(action))
	switch normalized {
	case "sleep", "restart", "shutdown", "display_off":
		return true
	default:
		return strings.HasPrefix(normalized, "shutdown_schedule_") ||
			strings.HasPrefix(normalized, "restart_schedule_") ||
			strings.HasPrefix(normalized, "display_power_off_") ||
			strings.HasPrefix(normalized, "display_sleep_") ||
			isDangerousDisplayVCPAction(normalized)
	}
}

func isDangerousDisplayVCPAction(action string) bool {
	if !strings.HasPrefix(action, "display_vcp_") {
		return false
	}
	rest := strings.TrimPrefix(action, "display_vcp_")
	codeText, rest, ok := strings.Cut(rest, "_")
	if !ok {
		return false
	}
	valueText, _, ok := strings.Cut(rest, "_")
	if !ok {
		return false
	}
	code, err := parseDisplayActionUint(codeText)
	if err != nil || code != 0xD6 {
		return false
	}
	value, err := parseDisplayActionUint(valueText)
	return err == nil && value != 0x01
}

func parseDisplayActionUint(value string) (uint64, error) {
	text := strings.TrimSpace(value)
	base := 10
	digits := text
	if strings.HasPrefix(strings.ToLower(digits), "0x") {
		base = 16
		digits = digits[2:]
	} else if strings.ContainsAny(strings.ToLower(digits), "abcdef") {
		base = 16
	}
	return strconv.ParseUint(digits, base, 32)
}
