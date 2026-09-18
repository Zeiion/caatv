package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *App) logEvent(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	a.logger.Println(message)

	a.eventMu.Lock()
	defer a.eventMu.Unlock()

	a.events = append([]Event{{
		At:      time.Now(),
		Message: message,
	}}, a.events...)
	if len(a.events) > 32 {
		a.events = a.events[:32]
	}
}

func (a *App) listEvents() []Event {
	a.eventMu.Lock()
	defer a.eventMu.Unlock()

	out := make([]Event, len(a.events))
	copy(out, a.events)
	return out
}

func (a *App) logSnapshot(limit int) (LogSnapshot, error) {
	logPath := filepath.Join(a.store.DataDir(), "logs", "caatv.log")
	lines, err := readRecentLines(logPath, limit, 256*1024)
	if err != nil {
		return LogSnapshot{}, err
	}
	return LogSnapshot{Path: logPath, Lines: lines}, nil
}

func readRecentLines(path string, limit int, maxBytes int64) ([]string, error) {
	if limit <= 0 {
		limit = 120
	}
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("读取日志失败: %w", err)
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("读取日志状态失败: %w", err)
	}
	start := int64(0)
	if stat.Size() > maxBytes {
		start = stat.Size() - maxBytes
	}
	if _, err := file.Seek(start, 0); err != nil {
		return nil, fmt.Errorf("定位日志失败: %w", err)
	}
	buffer, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("读取日志失败: %w", err)
	}

	content := strings.ReplaceAll(string(buffer), "\r\n", "\n")
	lines := strings.Split(content, "\n")
	if start > 0 && len(lines) > 0 {
		lines = lines[1:]
	}
	if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	if lines == nil {
		return []string{}, nil
	}
	return lines, nil
}
