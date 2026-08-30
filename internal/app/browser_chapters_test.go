package app

import (
	"context"
	"math"
	"testing"
)

func TestBrowserChaptersUseReportedCuesAndTargetExactPage(t *testing.T) {
	source, err := sanitizeBrowserSource(BrowserSource{
		URL:    "https://video.example/watch/chapters",
		PageID: "chapter-page",
		Title:  "Chapter fixture",
		Player: &BrowserPlayerState{Present: true, Status: "playing", PositionSeconds: 130, DurationSeconds: 600},
		Chapters: []BrowserChapter{
			{Title: "深入", StartSeconds: 240, EndSeconds: 420},
			{Title: "开场", StartSeconds: 0, EndSeconds: 90},
			{Title: "准备", StartSeconds: 90, EndSeconds: 240},
			{Title: "重复时间", StartSeconds: 90, EndSeconds: 200},
			{Title: "负数", StartSeconds: -1},
			{Title: "超出时长", StartSeconds: 900},
			{Title: "非数字", StartSeconds: math.NaN()},
			{Title: "", StartSeconds: 500},
		},
	})
	if err != nil {
		t.Fatalf("sanitizeBrowserSource: %v", err)
	}
	if len(source.Chapters) != 3 {
		t.Fatalf("chapters=%+v", source.Chapters)
	}
	for index, want := range []float64{0, 90, 240} {
		if source.Chapters[index].StartSeconds != want {
			t.Fatalf("chapter order=%+v", source.Chapters)
		}
	}

	application := &App{
		browserSource: source,
		browserSources: map[string]BrowserSource{
			source.PageID: source,
		},
	}
	if application.queueBrowserSourcePageCommand("select_chapter", 91, source.PageID) {
		t.Fatal("generic browser commands must not bypass reported chapter validation")
	}
	if application.browserCommand.Seq != 0 {
		t.Fatalf("rejected generic chapter command changed sequence: %+v", application.browserCommand)
	}
	if err := application.performAction(context.Background(), actionRequest{
		Type:     "browser_chapter",
		Action:   "seek",
		TargetID: source.PageID,
		Value:    90.02,
	}); err != nil {
		t.Fatalf("select reported chapter: %v", err)
	}
	command := application.currentBrowserCommandSince("0")
	if command == nil || command.Action != "select_chapter" || command.PageID != source.PageID || command.Value != 90 || command.Label != "准备" {
		t.Fatalf("chapter command=%+v", command)
	}
	seq := command.Seq
	if err := application.queueBrowserChapterSelection(source.PageID, 91); err == nil {
		t.Fatal("unreported chapter position must be rejected")
	}
	if application.browserCommand.Seq != seq {
		t.Fatalf("rejected chapter changed command: %+v", application.browserCommand)
	}
}
