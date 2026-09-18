package app

import (
	"strconv"
	"strings"
)

func boundedInt(raw string, fallback, minValue, maxValue int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		value = fallback
	}
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func sanitizeLabel(label string) string {
	label = strings.TrimSpace(label)
	if label == "" {
		label = "Phone Remote"
	}
	if len([]rune(label)) > 24 {
		label = string([]rune(label)[:24])
	}
	return label
}

func sanitizeID(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	var builder strings.Builder
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
		case char >= 'A' && char <= 'Z':
			builder.WriteRune(char)
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		case char == '-' || char == '_':
			builder.WriteRune(char)
		}
	}
	out := builder.String()
	if len(out) > 48 {
		return out[:48]
	}
	return out
}

func trimRunes(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 {
		return value
	}
	runes := []rune(value)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

func sanitizeModifiers(modifiers []string) []string {
	allowed := map[string]bool{
		"alt": true, "ctrl": true, "shift": true, "win": true,
	}
	out := []string{}
	seen := map[string]bool{}
	for _, modifier := range modifiers {
		modifier = strings.ToLower(strings.TrimSpace(modifier))
		if !allowed[modifier] || seen[modifier] {
			continue
		}
		seen[modifier] = true
		out = append(out, modifier)
	}
	return out
}

func clampInt(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func firstURLInText(value string) string {
	for _, field := range strings.Fields(value) {
		candidate := strings.Trim(field, " \t\r\n\"'<>[](){}，。；、.,;!?:")
		if strings.HasPrefix(strings.ToLower(candidate), "http://") || strings.HasPrefix(strings.ToLower(candidate), "https://") {
			return candidate
		}
	}
	return ""
}
