package app

import (
	"caatv/internal/control"
	"strconv"
	"strings"
)

func applyDisplayAliases(displays []control.DisplayInfo, aliases map[string]string) {
	if len(displays) == 0 {
		return
	}
	for idx := range displays {
		displays[idx].Alias = ""
		displays[idx].Alias = displayAliasFor(displays[idx], aliases)
	}
}

func applyForegroundDisplayAlias(window *control.ForegroundWindowInfo, aliases map[string]string) {
	if window == nil || len(aliases) == 0 {
		return
	}
	for _, candidate := range foregroundDisplayAliasTargets(*window) {
		if alias := strings.TrimSpace(aliases[strings.TrimSpace(candidate)]); alias != "" {
			window.DisplayName = alias
			return
		}
	}
}

func displayAliasFor(display control.DisplayInfo, aliases map[string]string) string {
	if len(aliases) == 0 {
		return ""
	}
	for _, candidate := range displayAliasTargets(display) {
		if alias := strings.TrimSpace(aliases[strings.TrimSpace(candidate)]); alias != "" {
			return alias
		}
	}
	return ""
}

func displayAliasTargets(display control.DisplayInfo) []string {
	targets := []string{
		display.ID,
		display.DeviceName,
		display.MonitorID,
	}
	if display.Index > 0 {
		index := strconv.Itoa(display.Index)
		targets = append(targets, "display-"+index, "e"+index, index)
	}
	return compactUniqueStrings(targets)
}

func foregroundDisplayAliasTargets(window control.ForegroundWindowInfo) []string {
	targets := []string{window.DisplayID}
	if window.DisplayIndex > 0 {
		index := strconv.Itoa(window.DisplayIndex)
		targets = append(targets, "display-"+index, "e"+index, index)
	}
	return compactUniqueStrings(targets)
}

func compactUniqueStrings(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		out = append(out, value)
		seen[value] = true
	}
	return out
}

func inferSceneSuggestion(window control.ForegroundWindowInfo) *SceneSuggestion {
	haystack := strings.ToLower(strings.Join([]string{window.Title, window.Process, window.ClassName}, " "))
	if strings.TrimSpace(haystack) == "" {
		return nil
	}

	switch {
	case containsAny(haystack, "chrome", "msedge", "edge", "firefox", "brave", "opera", "vivaldi", "browser"):
		if containsAny(haystack, "bilibili", "youtube", "netflix", "iqiyi", "youku", "tencent video", "腾讯视频", "爱奇艺", "优酷", "哔哩哔哩", "b 站") {
			return &SceneSuggestion{ID: "video_web", Label: "视频网页", Hint: "切到视频面板", Tab: "media", Group: "playback", Confidence: "high"}
		}
		return &SceneSuggestion{ID: "browser", Label: "浏览器", Hint: "切到浏览器控制", Tab: "browser", Group: "navigation", Confidence: "high"}
	case containsAny(haystack, "potplayer", "vlc", "mpv", "player", "media player", "movies", "film", "video"):
		return &SceneSuggestion{ID: "player", Label: "播放器", Hint: "切到视频面板", Tab: "media", Group: "playback", Confidence: "high"}
	case containsAny(haystack, "explorer.exe", "cabinetwclass", "progman", "workerw", "shell_traywnd"):
		return &SceneSuggestion{ID: "desktop", Label: "桌面 / 文件", Hint: "切到键盘与快捷键", Tab: "keyboard", Group: "shortcuts", Confidence: "medium"}
	case containsAny(haystack, "code.exe", "notepad", "word", "excel", "powerpnt", "wps", "winword", "textinput", "edit"):
		return &SceneSuggestion{ID: "typing", Label: "输入窗口", Hint: "切到键盘输入", Tab: "keyboard", Group: "all", Confidence: "medium"}
	default:
		return &SceneSuggestion{ID: "general", Label: "当前窗口", Hint: "使用遥控盘或触控板", Tab: "keyboard", Group: "all", Confidence: "low"}
	}
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(value, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}
