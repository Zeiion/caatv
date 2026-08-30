package store

import (
	"path/filepath"
	"testing"
)

func TestPlaybackRulesPersistAndReplaceBySite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	state, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	first, err := state.UpsertPlaybackRule(PlaybackRule{Site: "www.bilibili.com", Label: "Bilibili", PlaybackRate: 1.25, Captions: "on"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Site != "bilibili.com" || first.PlaybackRate != 1.25 || first.Captions != "on" {
		t.Fatalf("unexpected first rule: %+v", first)
	}
	if _, err := state.UpsertPlaybackRule(PlaybackRule{Site: "bilibili.com", Label: "Bilibili", PlaybackRate: 1.5, Captions: "off", TargetDisplayID: "display-2", AutoFullscreen: true, AutoAudioFocus: true}); err != nil {
		t.Fatal(err)
	}
	reopened, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	rules := reopened.PlaybackRules()
	if len(rules) != 1 || rules[0].PlaybackRate != 1.5 || rules[0].Captions != "off" || rules[0].TargetDisplayID != "display-2" || !rules[0].AutoFullscreen || !rules[0].AutoAudioFocus {
		t.Fatalf("unexpected persisted rules: %+v", rules)
	}
}
