package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// persistLocked commits a complete snapshot while the caller holds mu. Every
// failed write restores the last committed state before readers can observe it.
func (s *Store) persistLocked() (err error) {
	defer func() {
		if err != nil && len(s.committed) > 0 {
			var previous State
			// committed contains only JSON produced successfully by this store.
			if decodeErr := json.Unmarshal(s.committed, &previous); decodeErr != nil {
				err = fmt.Errorf("%w; restore state: %v", err, decodeErr)
				return
			}
			s.data = previous
		}
	}()
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	if err := writeStateFile(s.path, data); err != nil {
		return err
	}
	s.committed = data
	return nil
}

// A unique file in the same directory keeps replacement on the same volume.
// CreateTemp uses 0600 because the state includes paired-device credentials.
func writeStateFile(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".caatv-state-*")
	if err != nil {
		return fmt.Errorf("create state snapshot: %w", err)
	}
	temp := file.Name()
	defer os.Remove(temp)
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("write state snapshot: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync state snapshot: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close state snapshot: %w", err)
	}
	if err := os.Rename(temp, path); err != nil {
		return fmt.Errorf("replace state snapshot: %w", err)
	}
	return nil
}

func cloneMacro(macro Macro) Macro {
	macro.Steps = slices.Clone(macro.Steps)
	for i := range macro.Steps {
		macro.Steps[i].Modifiers = slices.Clone(macro.Steps[i].Modifiers)
	}
	return macro
}
