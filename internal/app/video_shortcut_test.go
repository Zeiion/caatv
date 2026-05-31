package app

import (
	"context"
	"testing"
)

func TestVideoWebsiteShortcuts(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	ctx := context.Background()

	for _, action := range []string{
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
		"key:d",
		"key:w",
		"key:f",
		"key:bracketleft",
		"key:bracketright",
	})
}
