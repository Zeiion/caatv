package app

import "time"

// NVA uses seconds for OnProgress, and state 6 (EOF) to ask the sender
// to advance its own playlist. Reference: https://www.xfangfang.cn/028
func (s *nvaSession) playbackLoop(done <-chan struct{}) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-s.app.done:
			_ = s.conn.Close()
			return
		case <-ticker.C:
			if err := s.syncPlayback(); err != nil {
				_ = s.conn.Close()
				return
			}
		}
	}
}

func (s *nvaSession) syncPlayback() error {
	s.playbackMu.Lock()
	defer s.playbackMu.Unlock()
	status := s.app.currentCastStatus()
	state := nvaPlaybackState(status)
	if status.Source != "哔哩必连" || status.ID == "" {
		// Another source taking over is a stop, never EOF for the old sender.
		if s.lastCastID == "" {
			return nil
		}
		state = 7
	}
	// Do not replay an old EOF on RESTORE: it could skip the next episode twice.
	if state == 6 {
		if s.lastEndedID == status.ID {
			return nil
		}
		if s.lastCastID != status.ID {
			state = 7
		}
	}
	if status.Source == "哔哩必连" && ((status.Active && state != 7) || (state == 6 && s.lastPlayState != 6)) {
		position := status.PositionSeconds
		if state == 6 && status.DurationSeconds > 0 {
			position = status.DurationSeconds
		}
		if err := s.sendCommand("OnProgress", map[string]any{
			"position": int(position), "duration": int(status.DurationSeconds),
		}); err != nil {
			return err
		}
	}
	if s.lastCastID != status.ID || s.lastPlayState != state {
		if err := s.sendCommand("OnPlayState", map[string]any{"playState": state}); err != nil {
			return err
		}
		s.lastCastID, s.lastPlayState = status.ID, state
	}
	if status.Status == "ended" {
		s.lastEndedID = status.ID
	}
	return nil
}

func nvaPlaybackState(status CastStatus) int {
	switch status.Status {
	case "ended":
		if !status.suppressAutoNext {
			return 6
		}
	case "loading", "loaded":
		if status.Active {
			return 3
		}
	case "playing":
		if status.Active {
			return 4
		}
	case "paused":
		if status.Active {
			return 5
		}
	}
	return 7
}
