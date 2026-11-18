package store

import (
	"path/filepath"
	"testing"
)

func TestReceiverIdentitySurvivesRestartAndConfigImport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := s.EnsureReceiverID("legacy-wlan-identity"); err != nil || id != "legacy-wlan-identity" {
		t.Fatalf("migration lost existing phone identity: %q %v", id, err)
	}
	s, err = New(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportConfig(State{ReceiverID: "other-computer"}); err != nil {
		t.Fatal(err)
	}
	if id, err := s.EnsureReceiverID("different-ip-or-name"); err != nil || id != "legacy-wlan-identity" {
		t.Fatalf("network/config change replaced local identity: %q %v", id, err)
	}
}
