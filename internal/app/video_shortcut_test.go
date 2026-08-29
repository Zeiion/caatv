package app

import (
	"context"
	"strings"
	"testing"
)

func TestVideoWebsiteShortcuts(t *testing.T) {
	t.Parallel()

	executor := &shortcutRecordingExecutor{recordingExecutor: &recordingExecutor{}}
	application := newMacroTestApp(t, executor)
	ctx := context.Background()

	for _, action := range []string{
		"video_seek_back",
		"video_seek_back_30",
		"space",
		"video_seek_forward",
		"video_seek_forward_30",
		"video_danmaku_toggle",
		"video_web_fullscreen",
		"video_player_fullscreen",
		"video_prev_episode",
		"video_next_episode",
	} {
		if err := application.runShortcut(ctx, action); err != nil {
			t.Fatalf("run shortcut %s: %v", action, err)
		}
	}

	executor.assertCalls(t, []string{
		"key:left",
		"key:left",
		"key:left",
		"key:left",
		"key:space",
		"key:right",
		"key:right",
		"key:right",
		"key:right",
		"key:d",
		"key:w",
		"key:f",
		"key:bracketleft",
		"key:bracketright",
	})
}

func TestThirtySecondVideoActionsMapToBrowserCommands(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		action  string
		command string
	}{
		{action: "video_seek_back_30", command: "seek_back_30"},
		{action: "video_seek_forward_30", command: "seek_forward_30"},
	} {
		if got := browserCommandForVideoAction(test.action); got != test.command {
			t.Errorf("browser command for %s = %q, want %q", test.action, got, test.command)
		}
	}
}

type shortcutRecordingExecutor struct {
	*recordingExecutor
}

func (r *shortcutRecordingExecutor) KeyTap(_ context.Context, key string, modifiers []string) error {
	parts := append(append([]string{}, modifiers...), key)
	call := "key:" + strings.Join(parts, "+")
	r.record(call)
	return r.errFor(call)
}

func TestBrowserTabShortcuts(t *testing.T) {
	t.Parallel()

	executor := &shortcutRecordingExecutor{recordingExecutor: &recordingExecutor{}}
	application := newMacroTestApp(t, executor)
	ctx := context.Background()

	for _, action := range []string{
		"browser_prev_tab",
		"browser_next_tab",
		"browser_new_tab",
		"browser_close_tab",
		"browser_reopen_tab",
	} {
		if err := application.runShortcut(ctx, action); err != nil {
			t.Fatalf("run shortcut %s: %v", action, err)
		}
	}

	executor.assertCalls(t, []string{
		"key:ctrl+shift+tab",
		"key:ctrl+tab",
		"key:ctrl+t",
		"key:ctrl+w",
		"key:ctrl+shift+t",
	})
}
