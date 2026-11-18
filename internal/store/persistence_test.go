package store

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFailedPersistenceRollsBackAllState(t *testing.T) {
	mutations := map[string]func(*Store) error{
		"receiver identity": func(s *Store) error { _, err := s.EnsureReceiverID("existing-host"); return err },
		"pair":              func(s *Store) error { _, err := s.PairDevice("new phone"); return err },
		"trust":             func(s *Store) error { return s.SetTrustedLANEnabled(!s.TrustedLANEnabled()) },
		"alias":             func(s *Store) error { _, err := s.SetDisplayAlias("E1", "TV"); return err },
		"queue": func(s *Store) error {
			return s.SetCastQueue([]CastQueueItem{{ID: "new", URL: "https://example.com/movie.mp4"}})
		},
		"playback mode": func(s *Store) error { return s.SetCastQueuePlaybackMode("repeat_all") },
		"macro": func(s *Store) error {
			_, err := s.UpsertMacro(Macro{ID: "new", Name: "test", Steps: []MacroStep{{Type: "key", Key: "enter"}}})
			return err
		},
		"rule": func(s *Store) error {
			_, err := s.UpsertPlaybackRule(PlaybackRule{Site: "example.com", PlaybackRate: 1.5})
			return err
		},
		"import": func(s *Store) error {
			_, err := s.ImportConfig(State{DisplayAliases: map[string]string{"E1": "TV"}, CastQueuePlaybackMode: "repeat_all"})
			return err
		},
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "state.json")
			s, err := New(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.PairDevice("existing phone"); err != nil {
				t.Fatal(err)
			}
			// Reload exercises the rollback snapshot initialized by load as well.
			s, err = New(path)
			if err != nil {
				t.Fatal(err)
			}
			before, err := json.Marshal(s.data)
			if err != nil {
				t.Fatal(err)
			}
			disk, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			backup := path + ".saved"
			if err := os.Rename(path, backup); err != nil {
				t.Fatal(err)
			}
			// A directory at the destination fails replacement on Windows and Unix.
			if err := os.Mkdir(path, 0700); err != nil {
				t.Fatal(err)
			}
			if err := mutate(s); err == nil {
				t.Fatal("expected write failure")
			}
			after, err := json.Marshal(s.data)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("failed mutation changed in-memory state")
			}
			persisted, err := os.ReadFile(backup)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(disk, persisted) {
				t.Fatal("previous snapshot changed")
			}
			leftovers, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".caatv-state-*"))
			if err != nil {
				t.Fatal(err)
			}
			if len(leftovers) != 0 {
				t.Fatalf("temporary snapshots leaked: %v", leftovers)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(backup, path); err != nil {
				t.Fatal(err)
			}
			if _, err := s.PairDevice("recovered phone"); err != nil {
				t.Fatal(err)
			}
			reloaded, err := New(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(reloaded.ListPairedDevices()) != 2 {
				t.Fatal("store did not recover after failure")
			}
		})
	}
}

func TestEncodingFailureRollsBack(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	before := len(s.Macros())
	_, err = s.UpsertMacro(Macro{ID: "invalid", Steps: []MacroStep{{Value: math.NaN()}}})
	if err == nil {
		t.Fatal("expected encoding failure")
	}
	if len(s.Macros()) != before {
		t.Fatal("invalid macro remained in memory")
	}
}

func TestStateCredentialsUsePrivatePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits do not model Windows ACLs")
	}
	path := filepath.Join(t.TempDir(), "state.json")
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PairDevice("phone"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("state mode: %v", info.Mode())
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := New(path); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatal("legacy permissions were not tightened")
	}
}

func TestMacroSnapshotsDoNotShareMutableSteps(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	input := Macro{ID: "copy-test", Steps: []MacroStep{{Type: "key", Key: "a", Modifiers: []string{"ctrl"}}}}
	saved, err := s.UpsertMacro(input)
	if err != nil {
		t.Fatal(err)
	}
	input.Steps[0].Key = "b"
	saved.Steps[0].Modifiers[0] = "alt"
	snapshot, ok := s.FindMacro(input.ID)
	if !ok {
		t.Fatal("missing macro")
	}
	if snapshot.Steps[0].Key != "a" || snapshot.Steps[0].Modifiers[0] != "ctrl" {
		t.Fatal("input escaped into store")
	}
	snapshot.Steps[0].Key = "c"
	for _, macro := range s.Macros() {
		if macro.ID == input.ID {
			macro.Steps[0].Modifiers[0] = "shift"
		}
	}
	snapshot, _ = s.FindMacro(input.ID)
	if snapshot.Steps[0].Key != "a" || snapshot.Steps[0].Modifiers[0] != "ctrl" {
		t.Fatal("read snapshot escaped into store")
	}
}
