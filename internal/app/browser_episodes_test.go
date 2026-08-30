package app

import (
	"context"
	"testing"
)

func TestBrowserEpisodesSanitizedAndSelectionTargetsReportedPage(t *testing.T) {
	source, err := sanitizeBrowserSource(BrowserSource{
		URL:    "https://www.bilibili.com/video/BV1TEST?p=2",
		PageID: "episode-page",
		Title:  "测试分 P",
		Player: &BrowserPlayerState{Present: true, Status: "playing", DurationSeconds: 600},
		Episodes: []BrowserEpisode{
			{URL: "/video/BV1TEST?p=1", Title: "P1 开始", Type: "Bilibili 分 P", Index: 1},
			{URL: "/video/BV1TEST?p=2", Title: "P2 当前", Type: "Bilibili 分 P", Index: 2, Current: true},
			{URL: "/video/BV1TEST?p=3", Title: "P3 继续", Type: "Bilibili 分 P", Index: 3, Current: true},
			{URL: "javascript:alert(1)", Title: "无效"},
			{URL: "/video/BV1TEST?p=3", Title: "重复"},
		},
	})
	if err != nil {
		t.Fatalf("sanitizeBrowserSource: %v", err)
	}
	if len(source.Episodes) != 3 {
		t.Fatalf("episodes=%+v", source.Episodes)
	}
	current := 0
	for _, episode := range source.Episodes {
		if episode.Current {
			current++
		}
	}
	if current != 1 || !source.Episodes[1].Current {
		t.Fatalf("current episode must be unique: %+v", source.Episodes)
	}

	application := &App{
		browserSource: source,
		browserSources: map[string]BrowserSource{
			source.PageID: source,
		},
	}
	if err := application.performAction(context.Background(), actionRequest{
		Type:     "browser_episode",
		Action:   "select",
		TargetID: source.PageID,
		Text:     "https://www.bilibili.com/video/BV1TEST?p=3",
	}); err != nil {
		t.Fatalf("select reported episode: %v", err)
	}
	command := application.currentBrowserCommandSince("0")
	if command == nil || command.Action != "select_episode" || command.PageID != source.PageID || command.TargetURL != "https://www.bilibili.com/video/BV1TEST?p=3" {
		t.Fatalf("episode command=%+v", command)
	}
	seq := command.Seq
	if err := application.queueBrowserEpisodeSelection(source.PageID, "https://example.com/not-reported"); err == nil {
		t.Fatal("unreported target must be rejected")
	}
	if application.browserCommand.Seq != seq {
		t.Fatalf("rejected selection changed command: %+v", application.browserCommand)
	}
	if err := application.queueBrowserEpisodeSelection(source.PageID, source.Episodes[1].URL); err == nil {
		t.Fatal("current episode must not be queued again")
	}
}
