package store

import (
	"path/filepath"
	"testing"
)

func TestCastPlaybackProgressPersistsAndClearsAcrossCollections(t *testing.T) {
	state, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	const mediaURL = "https://example.com/series/episode-1.mp4"
	if _, err := state.RememberCastHistory(CastHistoryItem{URL: mediaURL, Title: "第一集"}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.SaveCastFavorite(CastFavoriteItem{URL: mediaURL, Title: "第一集"}); err != nil {
		t.Fatal(err)
	}
	if updated, err := state.UpdateCastPlaybackProgress(mediaURL, 754.9, 1800.4, false, true); err != nil || !updated {
		t.Fatalf("update=%v err=%v", updated, err)
	}
	history := state.CastHistory()
	favorites := state.CastFavorites()
	if history[0].ResumeSeconds != 754 || history[0].DurationSeconds != 1800 {
		t.Fatalf("unexpected history progress: %+v", history[0])
	}
	if favorites[0].ResumeSeconds != 754 || favorites[0].DurationSeconds != 1800 {
		t.Fatalf("unexpected favorite progress: %+v", favorites[0])
	}

	if _, err := state.RememberCastHistory(CastHistoryItem{URL: mediaURL, Title: "第一集（更新）"}); err != nil {
		t.Fatal(err)
	}
	if got := state.CastHistory()[0].ResumeSeconds; got != 754 {
		t.Fatalf("remembering history erased resume point: %v", got)
	}
	if updated, err := state.UpdateCastPlaybackProgress(mediaURL, 1800, 1800, true, true); err != nil || !updated {
		t.Fatalf("complete update=%v err=%v", updated, err)
	}
	if got := state.CastHistory()[0].ResumeSeconds; got != 0 {
		t.Fatalf("completed history resume=%v", got)
	}
	if got := state.CastFavorites()[0].ResumeSeconds; got != 0 {
		t.Fatalf("completed favorite resume=%v", got)
	}
}

func TestCastFavoriteInheritsHistoryResumePoint(t *testing.T) {
	state, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	const mediaURL = "https://example.com/movie.mp4"
	if _, err := state.RememberCastHistory(CastHistoryItem{URL: mediaURL, Title: "电影"}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.UpdateCastPlaybackProgress(mediaURL, 480, 5400, false, true); err != nil {
		t.Fatal(err)
	}
	favorites, err := state.SaveCastFavorite(CastFavoriteItem{URL: mediaURL, Title: "电影"})
	if err != nil {
		t.Fatal(err)
	}
	if len(favorites) != 1 || favorites[0].ResumeSeconds != 480 || favorites[0].DurationSeconds != 5400 {
		t.Fatalf("favorite did not inherit resume point: %+v", favorites)
	}
}

func TestCastPlaybackProgressRejectsShortOrFinishedMedia(t *testing.T) {
	state, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	const mediaURL = "https://example.com/clip.mp4"
	if _, err := state.RememberCastHistory(CastHistoryItem{URL: mediaURL}); err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct{ position, duration float64 }{{20, 300}, {35, 55}, {285, 300}} {
		if _, err := state.UpdateCastPlaybackProgress(mediaURL, sample.position, sample.duration, false, true); err != nil {
			t.Fatal(err)
		}
		if got := state.CastHistory()[0].ResumeSeconds; got != 0 {
			t.Fatalf("sample %+v produced resume=%v", sample, got)
		}
	}
}
