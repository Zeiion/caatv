package control

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type castPageInputState int32

const (
	castPageInputUnknown castPageInputState = iota
	castPageInputInactive
	castPageInputActive
)

const (
	castPageProfileNotRunningExit = 10
	castPageWindowMissingExit     = 11
	castPageProfileQueryExit      = 12
	castPageProfilePIDMarker      = "CAATV_CAST_PAGE_PID="
	castReceiverIdentityMarker    = "CAATV_CAST_RECEIVER_IDENTITY="
	castPagePointerMargin         = int32(2)
)

type castReceiverWindowIdentity struct {
	pid  uint32
	hwnd uint64
}

type castPageProfileFailure struct {
	state    castPageInputState
	required bool
	err      error
}

func classifyCastPageProfileFailure(current castPageInputState, exitCode int, detail string) castPageProfileFailure {
	detail = strings.TrimSpace(detail)
	suffix := ""
	if detail != "" {
		suffix = "（" + detail + "）"
	}

	switch exitCode {
	case castPageProfileNotRunningExit:
		if current == castPageInputUnknown {
			return castPageProfileFailure{state: castPageInputInactive}
		}
		return castPageProfileFailure{
			state:    castPageInputActive,
			required: true,
			err:      fmt.Errorf("网页投屏专用窗口已退出，已拒绝输入以防误操作其他窗口%s", suffix),
		}
	case castPageWindowMissingExit:
		return castPageProfileFailure{
			state:    castPageInputActive,
			required: true,
			err:      fmt.Errorf("网页投屏专用进程仍在运行，但找不到可见内容窗口；已拒绝输入%s", suffix),
		}
	case castPageProfileQueryExit:
		return castPageProfileFailure{
			state:    castPageInputActive,
			required: true,
			err:      fmt.Errorf("无法核对网页投屏专用 profile；已拒绝输入%s", suffix),
		}
	default:
		return castPageProfileFailure{
			state:    castPageInputActive,
			required: true,
			err:      fmt.Errorf("重新定位网页投屏专用窗口失败；已拒绝输入%s", suffix),
		}
	}
}

func parseCastPageProfilePID(output string) (uint32, error) {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	for idx := len(lines) - 1; idx >= 0; idx-- {
		line := strings.TrimSpace(lines[idx])
		if !strings.HasPrefix(line, castPageProfilePIDMarker) {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(line, castPageProfilePIDMarker))
		pid, err := strconv.ParseUint(value, 10, 32)
		if err != nil || pid == 0 {
			return 0, fmt.Errorf("网页投屏专用窗口返回了无效进程标识 %q", value)
		}
		return uint32(pid), nil
	}
	return 0, fmt.Errorf("网页投屏专用窗口没有返回进程标识")
}

func parseCastReceiverWindowIdentity(output string) (castReceiverWindowIdentity, error) {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	for idx := len(lines) - 1; idx >= 0; idx-- {
		line := strings.TrimSpace(lines[idx])
		if !strings.HasPrefix(line, castReceiverIdentityMarker) {
			continue
		}
		parts := strings.Split(strings.TrimSpace(strings.TrimPrefix(line, castReceiverIdentityMarker)), ",")
		if len(parts) != 2 {
			return castReceiverWindowIdentity{}, fmt.Errorf("媒体投屏窗口返回了无效身份 %q", line)
		}
		pid, pidErr := strconv.ParseUint(strings.TrimSpace(parts[0]), 10, 32)
		hwnd, hwndErr := strconv.ParseUint(strings.TrimSpace(parts[1]), 10, 64)
		if pidErr != nil || hwndErr != nil || pid == 0 || hwnd == 0 {
			return castReceiverWindowIdentity{}, fmt.Errorf("媒体投屏窗口返回了无效身份 %q", line)
		}
		return castReceiverWindowIdentity{pid: uint32(pid), hwnd: hwnd}, nil
	}
	return castReceiverWindowIdentity{}, errors.New("媒体投屏窗口没有返回进程与窗口身份")
}

func clampCastPagePointer(x, y float64, left, top, right, bottom int32) (int32, int32, error) {
	if right <= left || bottom <= top {
		return 0, 0, fmt.Errorf("网页投屏专用窗口边界无效；已拒绝输入")
	}
	if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
		return 0, 0, fmt.Errorf("网页投屏鼠标位移无效；已拒绝输入")
	}
	minX, maxX := float64(left), float64(right-1)
	minY, maxY := float64(top), float64(bottom-1)
	if right-left > castPagePointerMargin*2 {
		minX += float64(castPagePointerMargin)
		maxX -= float64(castPagePointerMargin)
	}
	if bottom-top > castPagePointerMargin*2 {
		minY += float64(castPagePointerMargin)
		maxY -= float64(castPagePointerMargin)
	}
	clampedX := math.Max(minX, math.Min(maxX, x))
	clampedY := math.Max(minY, math.Min(maxY, y))
	return int32(math.Round(clampedX)), int32(math.Round(clampedY)), nil
}
