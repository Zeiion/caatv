package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

type Launcher struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Kind        string    `json:"kind"`
	Target      string    `json:"target"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Fullscreen  bool      `json:"fullscreen"`
	LastUsedAt  time.Time `json:"lastUsedAt,omitempty"`
}

type TVProfile struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	LauncherID    string `json:"launcherId"`
	FullscreenKey string `json:"fullscreenKey"`
}

type PairedDevice struct {
	Token    string    `json:"token"`
	Label    string    `json:"label"`
	PairedAt time.Time `json:"pairedAt"`
	LastSeen time.Time `json:"lastSeen"`
}

type State struct {
	PairedDevices []PairedDevice `json:"pairedDevices"`
	Launchers     []Launcher     `json:"launchers"`
	TVProfiles    []TVProfile    `json:"tvProfiles"`
	TrustedLAN    *bool          `json:"trustedLAN,omitempty"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data State
}

func New(path string) (*Store, error) {
	s := &Store{path: path}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	if err := s.load(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bytes, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.data = defaultState()
			return s.persistLocked()
		}
		return err
	}

	if len(bytes) == 0 {
		s.data = defaultState()
		return s.persistLocked()
	}

	if err := json.Unmarshal(bytes, &s.data); err != nil {
		return fmt.Errorf("parse state: %w", err)
	}

	normalizeState(&s.data)
	return nil
}

func (s *Store) PairDevice(label string) (PairedDevice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	device := PairedDevice{
		Token:    randomToken(24),
		Label:    label,
		PairedAt: now,
		LastSeen: now,
	}
	s.data.PairedDevices = append([]PairedDevice{device}, s.data.PairedDevices...)
	if err := s.persistLocked(); err != nil {
		return PairedDevice{}, err
	}
	return device, nil
}

func (s *Store) ValidateToken(token string) (PairedDevice, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, device := range s.data.PairedDevices {
		if device.Token == token {
			return device, true
		}
	}
	return PairedDevice{}, false
}

func (s *Store) TouchDevice(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.PairedDevices {
		if s.data.PairedDevices[idx].Token == token {
			s.data.PairedDevices[idx].LastSeen = time.Now()
			return s.persistLocked()
		}
	}
	return nil
}

func (s *Store) ListPairedDevices() []PairedDevice {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]PairedDevice, len(s.data.PairedDevices))
	copy(out, s.data.PairedDevices)
	for i := range out {
		out[i].Token = ""
	}
	return out
}

func (s *Store) TrustedLANEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.data.TrustedLAN == nil {
		return true
	}
	return *s.data.TrustedLAN
}

func (s *Store) SetTrustedLANEnabled(enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data.TrustedLAN = boolPtr(enabled)
	return s.persistLocked()
}

func boolPtr(value bool) *bool {
	return &value
}

func (s *Store) Launchers() []Launcher {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Launcher, len(s.data.Launchers))
	copy(out, s.data.Launchers)
	slices.SortFunc(out, func(a, b Launcher) int {
		if !a.LastUsedAt.Equal(b.LastUsedAt) {
			if a.LastUsedAt.After(b.LastUsedAt) {
				return -1
			}
			return 1
		}
		if a.Category == b.Category {
			switch {
			case a.Name < b.Name:
				return -1
			case a.Name > b.Name:
				return 1
			default:
				return 0
			}
		}
		switch {
		case a.Category < b.Category:
			return -1
		case a.Category > b.Category:
			return 1
		default:
			return 0
		}
	})
	return out
}

func (s *Store) FindLauncher(id string) (Launcher, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, launcher := range s.data.Launchers {
		if launcher.ID == id {
			return launcher, true
		}
	}
	return Launcher{}, false
}

func (s *Store) MarkLauncherUsed(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.Launchers {
		if s.data.Launchers[idx].ID == id {
			s.data.Launchers[idx].LastUsedAt = time.Now()
			return s.persistLocked()
		}
	}
	return nil
}

func (s *Store) TVProfiles() []TVProfile {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]TVProfile, len(s.data.TVProfiles))
	copy(out, s.data.TVProfiles)
	return out
}

func (s *Store) FindTVProfile(id string) (TVProfile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, profile := range s.data.TVProfiles {
		if profile.ID == id {
			return profile, true
		}
	}
	return TVProfile{}, false
}

func (s *Store) persistLocked() error {
	bytes, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, bytes, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func normalizeState(state *State) {
	if len(state.Launchers) == 0 {
		state.Launchers = defaultState().Launchers
	}
	if len(state.TVProfiles) == 0 {
		state.TVProfiles = defaultState().TVProfiles
	}
	if state.PairedDevices == nil {
		state.PairedDevices = []PairedDevice{}
	}
	if state.TrustedLAN == nil {
		state.TrustedLAN = boolPtr(true)
	}
}

func defaultState() State {
	return State{
		PairedDevices: []PairedDevice{},
		TrustedLAN:    boolPtr(true),
		Launchers: []Launcher{
			{
				ID:          "bilibili",
				Name:        "Bilibili",
				Kind:        "url",
				Target:      "https://www.bilibili.com",
				Category:    "video",
				Description: "网页视频入口，适合 TV Mode。",
				Fullscreen:  true,
			},
			{
				ID:          "youtube",
				Name:        "YouTube",
				Kind:        "url",
				Target:      "https://www.youtube.com",
				Category:    "video",
				Description: "国际视频站点示例。",
				Fullscreen:  true,
			},
			{
				ID:          "netflix",
				Name:        "Netflix",
				Kind:        "url",
				Target:      "https://www.netflix.com",
				Category:    "video",
				Description: "流媒体示例入口。",
				Fullscreen:  true,
			},
			{
				ID:          "browser-home",
				Name:        "主页浏览器",
				Kind:        "url",
				Target:      "https://www.google.com",
				Category:    "utility",
				Description: "默认浏览器启动入口。",
				Fullscreen:  false,
			},
		},
		TVProfiles: []TVProfile{
			{
				ID:            "tv-bilibili",
				Name:          "Bilibili TV Mode",
				LauncherID:    "bilibili",
				FullscreenKey: "f11",
			},
			{
				ID:            "tv-youtube",
				Name:          "YouTube TV Mode",
				LauncherID:    "youtube",
				FullscreenKey: "f11",
			},
		},
	}
}

func randomToken(bytesLen int) string {
	buffer := make([]byte, bytesLen)
	if _, err := rand.Read(buffer); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buffer)
}
