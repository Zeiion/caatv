package control

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const windowsDisplayIDPrefix = "win-display-v1-"

// WindowsDisplayStableID returns an API-safe identifier derived from Windows'
// adapter and monitor identities. Enumeration index and screen bounds are
// deliberately excluded because both can change when the topology is rebuilt.
func WindowsDisplayStableID(deviceName, monitorID string) string {
	deviceName = strings.ToUpper(strings.TrimSpace(deviceName))
	monitorID = strings.ToUpper(strings.TrimSpace(monitorID))
	if deviceName == "" && monitorID == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(deviceName + "\x00" + monitorID))
	return windowsDisplayIDPrefix + hex.EncodeToString(digest[:16])
}

// ResolveWindowsDisplayTarget resolves a stable Windows display ID. Raw
// DeviceName/MonitorID values remain available to trusted control callers, but
// E/index selectors are presentation-only. Legacy display-N IDs are accepted
// only when the old enumeration index and Windows DeviceName ordinal produce a
// single unambiguous candidate.
func ResolveWindowsDisplayTarget(displays []DisplayInfo, target string) (DisplayInfo, error) {
	target = strings.TrimSpace(target)
	normalized := strings.ToLower(target)
	if normalized == "" {
		return DisplayInfo{}, fmt.Errorf("显示器标识不能为空")
	}

	direct := matchingWindowsDisplayIndexes(displays, func(display DisplayInfo) bool {
		return equalDisplayTarget(normalized, display.ID) ||
			equalDisplayTarget(normalized, display.DeviceName) ||
			equalDisplayTarget(normalized, display.MonitorID)
	})
	if len(direct) == 1 {
		return displays[direct[0]], nil
	}
	if len(direct) > 1 {
		return DisplayInfo{}, fmt.Errorf("显示器标识 %s 存在歧义（候选：%s），请刷新显示器列表并使用稳定 ID", target, windowsDisplayCandidateLabels(displays, direct))
	}

	if legacyNumber, legacy := parseLegacyWindowsDisplayID(normalized); legacy {
		candidates := matchingWindowsDisplayIndexes(displays, func(display DisplayInfo) bool {
			if display.Index == legacyNumber {
				return true
			}
			deviceNumber, ok := windowsDeviceNameOrdinal(display.DeviceName)
			return ok && deviceNumber == legacyNumber
		})
		switch len(candidates) {
		case 1:
			return displays[candidates[0]], nil
		case 0:
			return DisplayInfo{}, fmt.Errorf("旧显示器 ID %s 已失效，请刷新显示器列表并使用稳定 ID", target)
		default:
			return DisplayInfo{}, fmt.Errorf("旧显示器 ID %s 现在对应多个显示器（候选：%s），无法安全迁移；请刷新显示器列表并使用稳定 ID", target, windowsDisplayCandidateLabels(displays, candidates))
		}
	}
	if strings.HasPrefix(normalized, "display-") {
		return DisplayInfo{}, fmt.Errorf("旧显示器 ID %s 格式无效，请刷新显示器列表并使用稳定 ID", target)
	}
	if isWindowsDisplayPresentationSelector(normalized) {
		return DisplayInfo{}, fmt.Errorf("显示器 E/Index 编号 %s 仅用于展示，请刷新显示器列表并使用稳定 ID", target)
	}
	return DisplayInfo{}, fmt.Errorf("找不到显示器 %s，请刷新显示器列表", target)
}

func equalDisplayTarget(normalizedTarget, candidate string) bool {
	candidate = strings.ToLower(strings.TrimSpace(candidate))
	return candidate != "" && normalizedTarget == candidate
}

func matchingWindowsDisplayIndexes(displays []DisplayInfo, matches func(DisplayInfo) bool) []int {
	indexes := make([]int, 0, 1)
	for index, display := range displays {
		if matches(display) {
			indexes = append(indexes, index)
		}
	}
	return indexes
}

func parseLegacyWindowsDisplayID(target string) (int, bool) {
	const prefix = "display-"
	if !strings.HasPrefix(target, prefix) {
		return 0, false
	}
	numberText := strings.TrimPrefix(target, prefix)
	number, err := strconv.Atoi(numberText)
	if err != nil || number <= 0 || strconv.Itoa(number) != numberText {
		return 0, false
	}
	return number, true
}

func windowsDeviceNameOrdinal(deviceName string) (int, bool) {
	deviceName = strings.ToUpper(strings.TrimSpace(deviceName))
	deviceName = strings.TrimPrefix(deviceName, `\\.\`)
	const prefix = "DISPLAY"
	if !strings.HasPrefix(deviceName, prefix) {
		return 0, false
	}
	numberText := strings.TrimPrefix(deviceName, prefix)
	number, err := strconv.Atoi(numberText)
	if err != nil || number <= 0 || strconv.Itoa(number) != numberText {
		return 0, false
	}
	return number, true
}

func isWindowsDisplayPresentationSelector(target string) bool {
	if number, err := strconv.Atoi(target); err == nil && number > 0 && strconv.Itoa(number) == target {
		return true
	}
	if !strings.HasPrefix(target, "e") {
		return false
	}
	numberText := strings.TrimPrefix(target, "e")
	number, err := strconv.Atoi(numberText)
	return err == nil && number > 0 && strconv.Itoa(number) == numberText
}

func windowsDisplayCandidateLabels(displays []DisplayInfo, indexes []int) string {
	labels := make([]string, 0, len(indexes))
	for _, index := range indexes {
		if index < 0 || index >= len(displays) {
			continue
		}
		display := displays[index]
		label := strings.TrimSpace(display.ID)
		if label == "" {
			label = strings.TrimSpace(display.DeviceName)
		}
		if label == "" {
			label = fmt.Sprintf("E%d", display.Index)
		}
		labels = append(labels, label)
	}
	sort.Strings(labels)
	return strings.Join(labels, ", ")
}
