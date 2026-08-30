package store

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestCastQueuePersistsNormalizedBoundedClone(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	state, err := New(statePath)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	items := []CastQueueItem{
		{ID: " queue-0 ", URL: " https://example.com/0.mp4 ", Title: " Episode 0 ", Source: " Phone ", AddedBy: " Alice ", Mode: " media ", AudioDeviceID: " audio-1 ", ReceiverDisplayID: " display-2 ", StartTime: -10, AddedAt: now},
		{ID: "queue-0", URL: "https://example.com/duplicate-id.mp4", Title: "Duplicate ID", AddedAt: now},
		{ID: "queue-duplicate-url", URL: "https://example.com/0.mp4", Title: "Duplicate URL", AddedAt: now},
	}
	for index := 1; index <= 26; index++ {
		items = append(items, CastQueueItem{
			ID: fmt.Sprintf("queue-%d", index), URL: fmt.Sprintf("https://example.com/%d.mp4", index),
			Title: fmt.Sprintf("Episode %d", index), StartTime: float64(index), AddedAt: now.Add(time.Duration(index) * time.Second),
		})
	}
	if err := state.SetCastQueue(items); err != nil {
		t.Fatal(err)
	}

	got := state.CastQueue()
	if len(got) != maxCastQueueItems {
		t.Fatalf("queue length=%d want=%d", len(got), maxCastQueueItems)
	}
	if got[0].ID != "queue-0" || got[0].URL != "https://example.com/0.mp4" || got[0].Title != "Episode 0" || got[0].AddedBy != "Alice" || got[0].StartTime != 0 || !got[0].AddedAt.Equal(now) {
		t.Fatalf("first queue item was not normalized: %+v", got[0])
	}
	got[0].Title = "Mutated copy"
	if state.CastQueue()[0].Title != "Episode 0" {
		t.Fatal("CastQueue returned shared mutable state")
	}

	reloaded, err := New(statePath)
	if err != nil {
		t.Fatal(err)
	}
	restored := reloaded.CastQueue()
	if len(restored) != maxCastQueueItems || restored[0].Title != "Episode 0" || restored[len(restored)-1].ID != "queue-23" {
		t.Fatalf("unexpected restored queue: %+v", restored)
	}
}
