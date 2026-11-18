package store

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	Order       int       `json:"order,omitempty"`
	LastUsedAt  time.Time `json:"lastUsedAt,omitempty"`
}

type TVProfile struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	LauncherID    string `json:"launcherId"`
	FullscreenKey string `json:"fullscreenKey"`
}

type MacroStep struct {
	Type            string   `json:"type"`
	Action          string   `json:"action,omitempty"`
	Key             string   `json:"key,omitempty"`
	Modifiers       []string `json:"modifiers,omitempty"`
	Text            string   `json:"text,omitempty"`
	TargetID        string   `json:"targetId,omitempty"`
	Value           float64  `json:"value,omitempty"`
	DelayMS         int      `json:"delayMs,omitempty"`
	ContinueOnError bool     `json:"continueOnError,omitempty"`
}

type Macro struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Category    string      `json:"category,omitempty"`
	Icon        string      `json:"icon,omitempty"`
	Confirm     bool        `json:"confirm,omitempty"`
	Builtin     bool        `json:"builtin,omitempty"`
	Steps       []MacroStep `json:"steps"`
	LastUsedAt  time.Time   `json:"lastUsedAt,omitempty"`
}

type WakeTarget struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	MAC        string    `json:"mac"`
	Broadcast  string    `json:"broadcast"`
	Port       int       `json:"port"`
	CreatedAt  time.Time `json:"createdAt"`
	LastUsedAt time.Time `json:"lastUsedAt,omitempty"`
}

type CastHistoryItem struct {
	ID                string    `json:"id"`
	URL               string    `json:"url"`
	Title             string    `json:"title,omitempty"`
	Source            string    `json:"source,omitempty"`
	Mode              string    `json:"mode,omitempty"`
	AudioDeviceID     string    `json:"audioDeviceId,omitempty"`
	ReceiverDisplayID string    `json:"receiverDisplayId,omitempty"`
	LastCastAt        time.Time `json:"lastCastAt"`
	Count             int       `json:"count,omitempty"`
	ResumeSeconds     float64   `json:"resumeSeconds,omitempty"`
	DurationSeconds   float64   `json:"durationSeconds,omitempty"`
	ResumeUpdatedAt   time.Time `json:"resumeUpdatedAt,omitempty"`
}

type CastFavoriteItem struct {
	ID                string    `json:"id"`
	URL               string    `json:"url"`
	Title             string    `json:"title,omitempty"`
	Source            string    `json:"source,omitempty"`
	Mode              string    `json:"mode,omitempty"`
	AudioDeviceID     string    `json:"audioDeviceId,omitempty"`
	ReceiverDisplayID string    `json:"receiverDisplayId,omitempty"`
	SavedAt           time.Time `json:"savedAt"`
	LastUsedAt        time.Time `json:"lastUsedAt,omitempty"`
	ResumeSeconds     float64   `json:"resumeSeconds,omitempty"`
	DurationSeconds   float64   `json:"durationSeconds,omitempty"`
	ResumeUpdatedAt   time.Time `json:"resumeUpdatedAt,omitempty"`
}

// CastQueueItem is the restart-safe part of one pending cast. Runtime-only
// refresh credentials stay in the app layer and are intentionally excluded.
type CastQueueItem struct {
	ID                string    `json:"id"`
	URL               string    `json:"url"`
	Title             string    `json:"title,omitempty"`
	Source            string    `json:"source,omitempty"`
	AddedBy           string    `json:"addedBy,omitempty"`
	Mode              string    `json:"mode,omitempty"`
	AudioDeviceID     string    `json:"audioDeviceId,omitempty"`
	ReceiverDisplayID string    `json:"receiverDisplayId,omitempty"`
	StartTime         float64   `json:"startTime,omitempty"`
	AddedAt           time.Time `json:"addedAt"`
}

type PlaybackRule struct {
	Site            string    `json:"site"`
	Label           string    `json:"label,omitempty"`
	PlaybackRate    float64   `json:"playbackRate,omitempty"`
	Captions        string    `json:"captions,omitempty"`
	TargetDisplayID string    `json:"targetDisplayId,omitempty"`
	AutoFullscreen  bool      `json:"autoFullscreen,omitempty"`
	AutoAudioFocus  bool      `json:"autoAudioFocus,omitempty"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type PairedDevice struct {
	ID       string    `json:"id,omitempty"`
	Token    string    `json:"token"`
	Label    string    `json:"label"`
	PairedAt time.Time `json:"pairedAt"`
	LastSeen time.Time `json:"lastSeen"`
	Active   bool      `json:"active,omitempty"`
}

type State struct {
	ReceiverID            string             `json:"receiverId,omitempty"`
	PairedDevices         []PairedDevice     `json:"pairedDevices"`
	Launchers             []Launcher         `json:"launchers"`
	TVProfiles            []TVProfile        `json:"tvProfiles"`
	Macros                []Macro            `json:"macros"`
	WakeTargets           []WakeTarget       `json:"wakeTargets"`
	CastHistory           []CastHistoryItem  `json:"castHistory"`
	CastFavorites         []CastFavoriteItem `json:"castFavorites"`
	CastQueue             []CastQueueItem    `json:"castQueue,omitempty"`
	PlaybackRules         []PlaybackRule     `json:"playbackRules,omitempty"`
	DisplayAliases        map[string]string  `json:"displayAliases,omitempty"`
	CastQueuePlaybackMode string             `json:"castQueuePlaybackMode,omitempty"`
	TrustedLAN            *bool              `json:"trustedLAN,omitempty"`
}

type ConfigImportSummary struct {
	Launchers      int `json:"launchers"`
	TVProfiles     int `json:"tvProfiles"`
	Macros         int `json:"macros"`
	WakeTargets    int `json:"wakeTargets"`
	CastFavorites  int `json:"castFavorites"`
	CastHistory    int `json:"castHistory"`
	PlaybackRules  int `json:"playbackRules"`
	DisplayAliases int `json:"displayAliases"`
	PlaybackMode   int `json:"playbackMode"`
}

type Store struct {
	mu        sync.RWMutex
	path      string
	data      State
	committed []byte
}

const (
	maxCastHistoryItems   = 24
	maxCastFavoriteItems  = 48
	maxCastQueueItems     = 24
	maxPlaybackRules      = 32
	castResumeMinDuration = 60.0
	castResumeMinPosition = 30.0
	castResumeEndMargin   = 30.0
	castResumeEndRatio    = 0.95
	castResumeWriteEvery  = 15 * time.Second
)

func New(path string) (*Store, error) {
	s := &Store{path: path}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}

	if err := s.load(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) DataDir() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return filepath.Dir(s.path)
}

// EnsureReceiverID keeps the identity learned by existing phones on first
// upgrade. After that, a different address or device label cannot change it.
func (s *Store) EnsureReceiverID(legacyID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.ReceiverID != "" {
		return s.data.ReceiverID, nil
	}
	legacyID = strings.TrimSpace(legacyID)
	if legacyID == "" {
		return "", errors.New("receiver identity is required")
	}
	s.data.ReceiverID = legacyID
	if err := s.persistLocked(); err != nil {
		return "", err
	}
	return legacyID, nil
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bytes, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.data = defaultState()
			normalizeState(&s.data)
			return s.persistLocked()
		}
		return err
	}

	if len(bytes) == 0 {
		s.data = defaultState()
		normalizeState(&s.data)
		return s.persistLocked()
	}

	if err := json.Unmarshal(bytes, &s.data); err != nil {
		return fmt.Errorf("parse state: %w", err)
	}

	normalizeState(&s.data)
	s.committed, err = json.Marshal(s.data)
	if err != nil {
		return fmt.Errorf("snapshot state: %w", err)
	}
	return os.Chmod(s.path, 0o600)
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
	device.ID = DeviceID(device.Token)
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
		out[i].ID = DeviceID(out[i].Token)
		out[i].Token = ""
	}
	return out
}

func (s *Store) RenamePairedDevice(id, label string) (PairedDevice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.PairedDevices {
		if pairedDeviceMatches(s.data.PairedDevices[idx], id) {
			s.data.PairedDevices[idx].Label = label
			s.data.PairedDevices[idx].ID = DeviceID(s.data.PairedDevices[idx].Token)
			if err := s.persistLocked(); err != nil {
				return PairedDevice{}, err
			}
			return s.data.PairedDevices[idx], nil
		}
	}
	return PairedDevice{}, errors.New("配对设备不存在")
}

func (s *Store) RemovePairedDevice(id string) (PairedDevice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.PairedDevices {
		if pairedDeviceMatches(s.data.PairedDevices[idx], id) {
			device := s.data.PairedDevices[idx]
			device.ID = DeviceID(device.Token)
			s.data.PairedDevices = append(s.data.PairedDevices[:idx], s.data.PairedDevices[idx+1:]...)
			if err := s.persistLocked(); err != nil {
				return PairedDevice{}, err
			}
			return device, nil
		}
	}
	return PairedDevice{}, errors.New("配对设备不存在")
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
	sortLaunchers(out)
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

func (s *Store) UpsertLauncher(launcher Launcher) (Launcher, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if launcher.ID == "" {
		launcher.ID = "launcher-" + randomToken(6)
	}
	for idx := range s.data.Launchers {
		if s.data.Launchers[idx].ID == launcher.ID {
			launcher.LastUsedAt = s.data.Launchers[idx].LastUsedAt
			launcher.Order = s.data.Launchers[idx].Order
			s.data.Launchers[idx] = launcher
			s.syncLauncherTVProfileLocked(launcher)
			return launcher, s.persistLocked()
		}
	}
	if launcher.Order <= 0 {
		launcher.Order = s.nextLauncherOrderLocked()
	}
	s.data.Launchers = append(s.data.Launchers, launcher)
	s.syncLauncherTVProfileLocked(launcher)
	return launcher, s.persistLocked()
}

func (s *Store) ReorderLaunchers(ids []string) ([]Launcher, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	orderedIDs := []string{}
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		found := false
		for _, launcher := range s.data.Launchers {
			if launcher.ID == id {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("启动器不存在: %s", id)
		}
		seen[id] = true
		orderedIDs = append(orderedIDs, id)
	}
	if len(orderedIDs) == 0 {
		return nil, errors.New("启动器排序为空")
	}

	current := make([]Launcher, len(s.data.Launchers))
	copy(current, s.data.Launchers)
	sortLaunchers(current)

	next := make([]Launcher, 0, len(current))
	for _, id := range orderedIDs {
		for _, launcher := range current {
			if launcher.ID == id {
				next = append(next, launcher)
				break
			}
		}
	}
	for _, launcher := range current {
		if !seen[launcher.ID] {
			next = append(next, launcher)
		}
	}
	for idx := range next {
		next[idx].Order = (idx + 1) * 10
	}
	s.data.Launchers = next
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]Launcher, len(s.data.Launchers))
	copy(out, s.data.Launchers)
	return out, nil
}

func (s *Store) DeleteLauncher(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.Launchers {
		if s.data.Launchers[idx].ID != id {
			continue
		}
		s.data.Launchers = append(s.data.Launchers[:idx], s.data.Launchers[idx+1:]...)
		filtered := s.data.TVProfiles[:0]
		for _, profile := range s.data.TVProfiles {
			if profile.LauncherID != id {
				filtered = append(filtered, profile)
			}
		}
		s.data.TVProfiles = filtered
		return s.persistLocked()
	}
	return errors.New("启动器不存在")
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

func (s *Store) CastHistory() []CastHistoryItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]CastHistoryItem, len(s.data.CastHistory))
	copy(out, s.data.CastHistory)
	sortCastHistory(out)
	return out
}

func (s *Store) FindCastHistory(id string) (CastHistoryItem, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return CastHistoryItem{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.data.CastHistory {
		if castHistoryMatches(item, id) {
			return item, true
		}
	}
	return CastHistoryItem{}, false
}

func (s *Store) RememberCastHistory(item CastHistoryItem) ([]CastHistoryItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item.URL = strings.TrimSpace(item.URL)
	if item.URL == "" {
		return nil, errors.New("投屏链接不能为空")
	}
	item.ID = CastHistoryID(item.URL)
	item.Title = strings.TrimSpace(item.Title)
	item.Source = strings.TrimSpace(item.Source)
	item.Mode = strings.TrimSpace(item.Mode)
	item.AudioDeviceID = strings.TrimSpace(item.AudioDeviceID)
	item.ReceiverDisplayID = strings.TrimSpace(item.ReceiverDisplayID)
	item.LastCastAt = time.Now()
	if item.Count <= 0 {
		item.Count = 1
	}

	next := make([]CastHistoryItem, 0, len(s.data.CastHistory)+1)
	for _, existing := range s.data.CastHistory {
		if existing.ID != item.ID && existing.URL != item.URL {
			next = append(next, existing)
			continue
		}
		if item.Title == "" {
			item.Title = existing.Title
		}
		if item.Source == "" {
			item.Source = existing.Source
		}
		if item.Mode == "" {
			item.Mode = existing.Mode
		}
		if item.ReceiverDisplayID == "" {
			item.ReceiverDisplayID = existing.ReceiverDisplayID
		}
		if item.AudioDeviceID == "" {
			item.AudioDeviceID = existing.AudioDeviceID
		}
		if item.ResumeSeconds <= 0 {
			item.ResumeSeconds = existing.ResumeSeconds
			item.DurationSeconds = existing.DurationSeconds
			item.ResumeUpdatedAt = existing.ResumeUpdatedAt
		}
		item.Count = existing.Count + 1
	}
	s.data.CastHistory = append([]CastHistoryItem{item}, next...)
	if len(s.data.CastHistory) > maxCastHistoryItems {
		s.data.CastHistory = s.data.CastHistory[:maxCastHistoryItems]
	}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]CastHistoryItem, len(s.data.CastHistory))
	copy(out, s.data.CastHistory)
	return out, nil
}

func (s *Store) RemoveCastHistory(id string) ([]CastHistoryItem, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("最近投屏项不能为空")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	filtered := s.data.CastHistory[:0]
	removed := false
	for _, item := range s.data.CastHistory {
		if castHistoryMatches(item, id) {
			removed = true
			continue
		}
		filtered = append(filtered, item)
	}
	if !removed {
		return nil, errors.New("最近投屏项不存在")
	}
	s.data.CastHistory = filtered
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]CastHistoryItem, len(s.data.CastHistory))
	copy(out, s.data.CastHistory)
	return out, nil
}

func (s *Store) ClearCastHistory() ([]CastHistoryItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.CastHistory = []CastHistoryItem{}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	return []CastHistoryItem{}, nil
}

func (s *Store) UpdateCastHistoryDisplay(id string, receiverDisplayID string) ([]CastHistoryItem, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("最近投屏项不能为空")
	}
	receiverDisplayID = strings.TrimSpace(receiverDisplayID)

	s.mu.Lock()
	defer s.mu.Unlock()
	updated := false
	for index := range s.data.CastHistory {
		if !castHistoryMatches(s.data.CastHistory[index], id) {
			continue
		}
		s.data.CastHistory[index].ReceiverDisplayID = receiverDisplayID
		updated = true
		break
	}
	if !updated {
		return nil, errors.New("最近投屏项不存在")
	}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]CastHistoryItem, len(s.data.CastHistory))
	copy(out, s.data.CastHistory)
	sortCastHistory(out)
	return out, nil
}

func (s *Store) UpdateCastHistoryTitle(id string, title string) ([]CastHistoryItem, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("最近投屏项不能为空")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("最近投屏标题不能为空")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	updated := false
	for index := range s.data.CastHistory {
		if !castHistoryMatches(s.data.CastHistory[index], id) {
			continue
		}
		s.data.CastHistory[index].Title = title
		updated = true
		break
	}
	if !updated {
		return nil, errors.New("最近投屏项不存在")
	}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]CastHistoryItem, len(s.data.CastHistory))
	copy(out, s.data.CastHistory)
	sortCastHistory(out)
	return out, nil
}

func (s *Store) CastFavorites() []CastFavoriteItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]CastFavoriteItem, len(s.data.CastFavorites))
	copy(out, s.data.CastFavorites)
	sortCastFavorites(out)
	return out
}

func (s *Store) FindCastFavorite(id string) (CastFavoriteItem, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return CastFavoriteItem{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.data.CastFavorites {
		if castFavoriteMatches(item, id) {
			return item, true
		}
	}
	return CastFavoriteItem{}, false
}

func (s *Store) SaveCastFavorite(item CastFavoriteItem) ([]CastFavoriteItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item.URL = strings.TrimSpace(item.URL)
	if item.URL == "" {
		return nil, errors.New("收藏投屏链接不能为空")
	}
	item.ID = CastFavoriteID(item.URL)
	item.Title = strings.TrimSpace(item.Title)
	item.Source = strings.TrimSpace(item.Source)
	item.Mode = strings.TrimSpace(item.Mode)
	item.AudioDeviceID = strings.TrimSpace(item.AudioDeviceID)
	item.ReceiverDisplayID = strings.TrimSpace(item.ReceiverDisplayID)
	now := time.Now()
	item.SavedAt = now
	for _, history := range s.data.CastHistory {
		if history.URL == item.URL || history.ID == CastHistoryID(item.URL) {
			item.ResumeSeconds = history.ResumeSeconds
			item.DurationSeconds = history.DurationSeconds
			item.ResumeUpdatedAt = history.ResumeUpdatedAt
			break
		}
	}

	next := make([]CastFavoriteItem, 0, len(s.data.CastFavorites)+1)
	for _, existing := range s.data.CastFavorites {
		if !castFavoriteMatches(existing, item.ID) && existing.URL != item.URL {
			next = append(next, existing)
			continue
		}
		if item.Title == "" {
			item.Title = existing.Title
		}
		if item.Source == "" {
			item.Source = existing.Source
		}
		if item.Mode == "" {
			item.Mode = existing.Mode
		}
		if item.ReceiverDisplayID == "" {
			item.ReceiverDisplayID = existing.ReceiverDisplayID
		}
		if item.AudioDeviceID == "" {
			item.AudioDeviceID = existing.AudioDeviceID
		}
		if !existing.LastUsedAt.IsZero() {
			item.LastUsedAt = existing.LastUsedAt
		}
		if existing.ResumeSeconds > 0 {
			item.ResumeSeconds = existing.ResumeSeconds
			item.DurationSeconds = existing.DurationSeconds
			item.ResumeUpdatedAt = existing.ResumeUpdatedAt
		}
	}
	s.data.CastFavorites = append([]CastFavoriteItem{item}, next...)
	if len(s.data.CastFavorites) > maxCastFavoriteItems {
		s.data.CastFavorites = s.data.CastFavorites[:maxCastFavoriteItems]
	}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]CastFavoriteItem, len(s.data.CastFavorites))
	copy(out, s.data.CastFavorites)
	return out, nil
}

func (s *Store) MarkCastFavoriteUsed(rawURL string) (bool, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return false, nil
	}
	id := CastFavoriteID(rawURL)
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	for index := range s.data.CastFavorites {
		if !castFavoriteMatches(s.data.CastFavorites[index], id) && s.data.CastFavorites[index].URL != rawURL {
			continue
		}
		s.data.CastFavorites[index].LastUsedAt = now
		sortCastFavorites(s.data.CastFavorites)
		if err := s.persistLocked(); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// UpdateCastPlaybackProgress stores a content-level resume point in every
// matching history/favorite entry. Short clips and nearly-finished media do
// not expose a misleading continue action. Playing heartbeats are coalesced;
// pause, stop, seek, source switches and natural completion can force a write.
func (s *Store) UpdateCastPlaybackProgress(rawURL string, positionSeconds, durationSeconds float64, completed, force bool) (bool, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return false, nil
	}
	positionSeconds, durationSeconds = normalizeCastResume(positionSeconds, durationSeconds, completed)
	historyID := CastHistoryID(rawURL)
	favoriteID := CastFavoriteID(rawURL)
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	matched := false
	shouldPersist := false
	update := func(resume *float64, duration *float64, updatedAt *time.Time) {
		matched = true
		if !force && !updatedAt.IsZero() && now.Sub(*updatedAt) < castResumeWriteEvery && math.Abs(*resume-positionSeconds) < castResumeWriteEvery.Seconds() {
			return
		}
		if *resume == positionSeconds && *duration == durationSeconds && !force {
			return
		}
		*resume = positionSeconds
		*duration = durationSeconds
		*updatedAt = now
		shouldPersist = true
	}
	for index := range s.data.CastHistory {
		if s.data.CastHistory[index].URL == rawURL || s.data.CastHistory[index].ID == historyID {
			item := &s.data.CastHistory[index]
			update(&item.ResumeSeconds, &item.DurationSeconds, &item.ResumeUpdatedAt)
		}
	}
	for index := range s.data.CastFavorites {
		if s.data.CastFavorites[index].URL == rawURL || s.data.CastFavorites[index].ID == favoriteID {
			item := &s.data.CastFavorites[index]
			update(&item.ResumeSeconds, &item.DurationSeconds, &item.ResumeUpdatedAt)
		}
	}
	if !matched || !shouldPersist {
		return false, nil
	}
	if err := s.persistLocked(); err != nil {
		return false, err
	}
	return true, nil
}

func normalizeCastResume(positionSeconds, durationSeconds float64, completed bool) (float64, float64) {
	if math.IsNaN(positionSeconds) || math.IsInf(positionSeconds, 0) || positionSeconds < 0 {
		positionSeconds = 0
	}
	if math.IsNaN(durationSeconds) || math.IsInf(durationSeconds, 0) || durationSeconds < castResumeMinDuration {
		return 0, 0
	}
	durationSeconds = math.Floor(durationSeconds)
	positionSeconds = math.Min(math.Floor(positionSeconds), durationSeconds)
	if completed || positionSeconds < castResumeMinPosition || durationSeconds-positionSeconds <= castResumeEndMargin || positionSeconds/durationSeconds >= castResumeEndRatio {
		return 0, durationSeconds
	}
	return positionSeconds, durationSeconds
}

func (s *Store) UpdateCastFavoriteDisplay(id string, receiverDisplayID string) ([]CastFavoriteItem, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("收藏投屏项不能为空")
	}
	receiverDisplayID = strings.TrimSpace(receiverDisplayID)

	s.mu.Lock()
	defer s.mu.Unlock()
	updated := false
	for index := range s.data.CastFavorites {
		if !castFavoriteMatches(s.data.CastFavorites[index], id) {
			continue
		}
		s.data.CastFavorites[index].ReceiverDisplayID = receiverDisplayID
		updated = true
		break
	}
	if !updated {
		return nil, errors.New("收藏投屏项不存在")
	}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]CastFavoriteItem, len(s.data.CastFavorites))
	copy(out, s.data.CastFavorites)
	sortCastFavorites(out)
	return out, nil
}

func (s *Store) UpdateCastFavoriteTitle(id string, title string) ([]CastFavoriteItem, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("收藏投屏项不能为空")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("收藏投屏标题不能为空")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	updated := false
	for index := range s.data.CastFavorites {
		if !castFavoriteMatches(s.data.CastFavorites[index], id) {
			continue
		}
		s.data.CastFavorites[index].Title = title
		updated = true
		break
	}
	if !updated {
		return nil, errors.New("收藏投屏项不存在")
	}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]CastFavoriteItem, len(s.data.CastFavorites))
	copy(out, s.data.CastFavorites)
	sortCastFavorites(out)
	return out, nil
}

func (s *Store) RemoveCastFavorite(id string) ([]CastFavoriteItem, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("投屏收藏项不能为空")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	filtered := s.data.CastFavorites[:0]
	removed := false
	for _, item := range s.data.CastFavorites {
		if castFavoriteMatches(item, id) {
			removed = true
			continue
		}
		filtered = append(filtered, item)
	}
	if !removed {
		return nil, errors.New("投屏收藏项不存在")
	}
	s.data.CastFavorites = filtered
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make([]CastFavoriteItem, len(s.data.CastFavorites))
	copy(out, s.data.CastFavorites)
	return out, nil
}

func (s *Store) ClearCastFavorites() ([]CastFavoriteItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.CastFavorites = []CastFavoriteItem{}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	return []CastFavoriteItem{}, nil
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

func (s *Store) syncLauncherTVProfileLocked(launcher Launcher) {
	next := s.data.TVProfiles[:0]
	var existing TVProfile
	found := false
	for _, profile := range s.data.TVProfiles {
		if profile.LauncherID == launcher.ID {
			if !found {
				existing = profile
				found = true
			}
			continue
		}
		next = append(next, profile)
	}
	if launcher.Fullscreen {
		if existing.ID == "" {
			existing.ID = "tv-" + launcher.ID
		}
		existing.Name = launcher.Name + " TV Mode"
		existing.LauncherID = launcher.ID
		if strings.TrimSpace(existing.FullscreenKey) == "" {
			existing.FullscreenKey = "f11"
		}
		next = append(next, existing)
	}
	s.data.TVProfiles = next
}

func (s *Store) Macros() []Macro {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Macro, len(s.data.Macros))
	for i, macro := range s.data.Macros {
		out[i] = cloneMacro(macro)
	}
	slices.SortFunc(out, func(a, b Macro) int {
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

func (s *Store) FindMacro(id string) (Macro, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, macro := range s.data.Macros {
		if macro.ID == id {
			return cloneMacro(macro), true
		}
	}
	return Macro{}, false
}

func (s *Store) UpsertMacro(macro Macro) (Macro, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if macro.ID == "" {
		macro.ID = "macro-" + randomToken(6)
	}
	for idx := range s.data.Macros {
		if s.data.Macros[idx].ID == macro.ID {
			macro.LastUsedAt = s.data.Macros[idx].LastUsedAt
			if s.data.Macros[idx].Builtin {
				macro.Builtin = true
			}
			s.data.Macros[idx] = cloneMacro(macro)
			return macro, s.persistLocked()
		}
	}
	s.data.Macros = append([]Macro{cloneMacro(macro)}, s.data.Macros...)
	return macro, s.persistLocked()
}

func (s *Store) DeleteMacro(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.Macros {
		if s.data.Macros[idx].ID != id {
			continue
		}
		if s.data.Macros[idx].Builtin {
			return errors.New("内置宏不能删除")
		}
		s.data.Macros = append(s.data.Macros[:idx], s.data.Macros[idx+1:]...)
		return s.persistLocked()
	}
	return errors.New("宏命令不存在")
}

func (s *Store) MarkMacroUsed(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.Macros {
		if s.data.Macros[idx].ID == id {
			s.data.Macros[idx].LastUsedAt = time.Now()
			return s.persistLocked()
		}
	}
	return nil
}

func (s *Store) WakeTargets() []WakeTarget {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]WakeTarget, len(s.data.WakeTargets))
	copy(out, s.data.WakeTargets)
	slices.SortFunc(out, func(a, b WakeTarget) int {
		if !a.LastUsedAt.Equal(b.LastUsedAt) {
			if a.LastUsedAt.After(b.LastUsedAt) {
				return -1
			}
			return 1
		}
		if !a.CreatedAt.Equal(b.CreatedAt) {
			if a.CreatedAt.After(b.CreatedAt) {
				return -1
			}
			return 1
		}
		switch {
		case a.Name < b.Name:
			return -1
		case a.Name > b.Name:
			return 1
		default:
			return 0
		}
	})
	return out
}

func (s *Store) FindWakeTarget(id string) (WakeTarget, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, target := range s.data.WakeTargets {
		if wakeTargetMatches(target, id) {
			return target, true
		}
	}
	return WakeTarget{}, false
}

func (s *Store) UpsertWakeTarget(target WakeTarget) (WakeTarget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	if target.ID == "" {
		target.ID = WakeTargetID(target.MAC)
	}
	if target.CreatedAt.IsZero() {
		target.CreatedAt = now
	}
	if target.Port == 0 {
		target.Port = 9
	}
	if target.Broadcast == "" {
		target.Broadcast = "255.255.255.255"
	}
	for idx := range s.data.WakeTargets {
		if wakeTargetMatches(s.data.WakeTargets[idx], target.ID) || sameWakeMAC(s.data.WakeTargets[idx].MAC, target.MAC) {
			target.ID = s.data.WakeTargets[idx].ID
			target.CreatedAt = s.data.WakeTargets[idx].CreatedAt
			target.LastUsedAt = s.data.WakeTargets[idx].LastUsedAt
			s.data.WakeTargets[idx] = target
			return target, s.persistLocked()
		}
	}
	s.data.WakeTargets = append([]WakeTarget{target}, s.data.WakeTargets...)
	return target, s.persistLocked()
}

func (s *Store) DeleteWakeTarget(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.WakeTargets {
		if !wakeTargetMatches(s.data.WakeTargets[idx], id) {
			continue
		}
		s.data.WakeTargets = append(s.data.WakeTargets[:idx], s.data.WakeTargets[idx+1:]...)
		return s.persistLocked()
	}
	return errors.New("唤醒目标不存在")
}

func (s *Store) MarkWakeTargetUsed(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for idx := range s.data.WakeTargets {
		if wakeTargetMatches(s.data.WakeTargets[idx], id) {
			s.data.WakeTargets[idx].LastUsedAt = time.Now()
			return s.persistLocked()
		}
	}
	return nil
}

func (s *Store) DisplayAliases() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make(map[string]string, len(s.data.DisplayAliases))
	for target, alias := range s.data.DisplayAliases {
		out[target] = alias
	}
	return out
}

func (s *Store) SetDisplayAlias(target, alias string) (map[string]string, error) {
	return s.SetDisplayAliases([]string{target}, alias)
}

func (s *Store) SetDisplayAliases(targets []string, alias string) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	alias = strings.TrimSpace(alias)
	cleanTargets := make([]string, 0, len(targets))
	seenTargets := map[string]bool{}
	for _, target := range targets {
		target = strings.TrimSpace(target)
		if target == "" || seenTargets[target] {
			continue
		}
		cleanTargets = append(cleanTargets, target)
		seenTargets[target] = true
	}
	if len(cleanTargets) == 0 {
		return nil, errors.New("显示器目标不能为空")
	}
	if s.data.DisplayAliases == nil {
		s.data.DisplayAliases = map[string]string{}
	}
	for _, target := range cleanTargets {
		if alias == "" {
			delete(s.data.DisplayAliases, target)
		} else {
			s.data.DisplayAliases[target] = alias
		}
	}
	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(s.data.DisplayAliases))
	for key, value := range s.data.DisplayAliases {
		out[key] = value
	}
	return out, nil
}

func (s *Store) CastQueuePlaybackMode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizeCastQueuePlaybackMode(s.data.CastQueuePlaybackMode)
}

func (s *Store) SetCastQueuePlaybackMode(mode string) error {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "sequence" && mode != "repeat_one" && mode != "repeat_all" {
		return errors.New("投屏播放方式无效")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.CastQueuePlaybackMode = mode
	return s.persistLocked()
}

func (s *Store) CastQueue() []CastQueueItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneCastQueue(s.data.CastQueue)
}

func (s *Store) SetCastQueue(items []CastQueueItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.CastQueue = normalizeCastQueue(items)
	return s.persistLocked()
}

func (s *Store) ImportConfig(input State) (ConfigImportSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	summary := ConfigImportSummary{}

	for _, launcher := range input.Launchers {
		launcher.ID = strings.TrimSpace(launcher.ID)
		launcher.Name = strings.TrimSpace(launcher.Name)
		launcher.Kind = strings.TrimSpace(launcher.Kind)
		launcher.Target = strings.TrimSpace(launcher.Target)
		launcher.Category = strings.TrimSpace(launcher.Category)
		launcher.Description = strings.TrimSpace(launcher.Description)
		if launcher.Name == "" || launcher.Target == "" {
			continue
		}
		if launcher.ID == "" {
			launcher.ID = "launcher-" + randomToken(6)
		}
		if launcher.Order <= 0 {
			launcher.Order = s.nextLauncherOrderLocked()
		}
		replaced := false
		for idx := range s.data.Launchers {
			if s.data.Launchers[idx].ID != launcher.ID {
				continue
			}
			if launcher.LastUsedAt.IsZero() {
				launcher.LastUsedAt = s.data.Launchers[idx].LastUsedAt
			}
			s.data.Launchers[idx] = launcher
			replaced = true
			break
		}
		if !replaced {
			s.data.Launchers = append(s.data.Launchers, launcher)
		}
		summary.Launchers++
	}

	for _, profile := range input.TVProfiles {
		profile.ID = strings.TrimSpace(profile.ID)
		profile.Name = strings.TrimSpace(profile.Name)
		profile.LauncherID = strings.TrimSpace(profile.LauncherID)
		profile.FullscreenKey = strings.TrimSpace(profile.FullscreenKey)
		if profile.LauncherID == "" {
			continue
		}
		if profile.ID == "" {
			profile.ID = "tv-" + profile.LauncherID
		}
		replaced := false
		for idx := range s.data.TVProfiles {
			if s.data.TVProfiles[idx].ID != profile.ID && s.data.TVProfiles[idx].LauncherID != profile.LauncherID {
				continue
			}
			s.data.TVProfiles[idx] = profile
			replaced = true
			break
		}
		if !replaced {
			s.data.TVProfiles = append(s.data.TVProfiles, profile)
		}
		summary.TVProfiles++
	}

	for _, macro := range input.Macros {
		macro.ID = strings.TrimSpace(macro.ID)
		macro.Name = strings.TrimSpace(macro.Name)
		macro.Description = strings.TrimSpace(macro.Description)
		macro.Category = strings.TrimSpace(macro.Category)
		macro.Icon = strings.TrimSpace(macro.Icon)
		if macro.Name == "" || len(macro.Steps) == 0 {
			continue
		}
		if macro.ID == "" {
			macro.ID = "macro-" + randomToken(6)
		}
		replaced := false
		for idx := range s.data.Macros {
			if s.data.Macros[idx].ID != macro.ID {
				continue
			}
			if s.data.Macros[idx].Builtin {
				replaced = true
				break
			}
			if macro.LastUsedAt.IsZero() {
				macro.LastUsedAt = s.data.Macros[idx].LastUsedAt
			}
			s.data.Macros[idx] = cloneMacro(macro)
			replaced = true
			summary.Macros++
			break
		}
		if !replaced {
			s.data.Macros = append([]Macro{cloneMacro(macro)}, s.data.Macros...)
			summary.Macros++
		}
	}

	for _, target := range input.WakeTargets {
		target.ID = strings.TrimSpace(target.ID)
		target.Name = strings.TrimSpace(target.Name)
		target.MAC = strings.TrimSpace(target.MAC)
		target.Broadcast = strings.TrimSpace(target.Broadcast)
		if target.MAC == "" {
			continue
		}
		if target.ID == "" {
			target.ID = WakeTargetID(target.MAC)
		}
		if target.Broadcast == "" {
			target.Broadcast = "255.255.255.255"
		}
		if target.Port == 0 {
			target.Port = 9
		}
		missingCreatedAt := target.CreatedAt.IsZero()
		if missingCreatedAt {
			target.CreatedAt = time.Now()
		}
		replaced := false
		for idx := range s.data.WakeTargets {
			if !wakeTargetMatches(s.data.WakeTargets[idx], target.ID) && !sameWakeMAC(s.data.WakeTargets[idx].MAC, target.MAC) {
				continue
			}
			target.ID = s.data.WakeTargets[idx].ID
			if target.LastUsedAt.IsZero() {
				target.LastUsedAt = s.data.WakeTargets[idx].LastUsedAt
			}
			if missingCreatedAt {
				target.CreatedAt = s.data.WakeTargets[idx].CreatedAt
			}
			s.data.WakeTargets[idx] = target
			replaced = true
			break
		}
		if !replaced {
			s.data.WakeTargets = append([]WakeTarget{target}, s.data.WakeTargets...)
		}
		summary.WakeTargets++
	}

	for _, item := range input.CastFavorites {
		item.URL = strings.TrimSpace(item.URL)
		if item.URL == "" {
			continue
		}
		if item.ID == "" {
			item.ID = CastFavoriteID(item.URL)
		}
		replaced := false
		for idx := range s.data.CastFavorites {
			if !castFavoriteMatches(s.data.CastFavorites[idx], item.ID) && s.data.CastFavorites[idx].URL != item.URL {
				continue
			}
			if item.SavedAt.IsZero() {
				item.SavedAt = s.data.CastFavorites[idx].SavedAt
			}
			if item.LastUsedAt.IsZero() {
				item.LastUsedAt = s.data.CastFavorites[idx].LastUsedAt
			}
			s.data.CastFavorites[idx] = item
			replaced = true
			break
		}
		if !replaced {
			if item.SavedAt.IsZero() {
				item.SavedAt = time.Now()
			}
			s.data.CastFavorites = append([]CastFavoriteItem{item}, s.data.CastFavorites...)
		}
		summary.CastFavorites++
	}

	for _, item := range input.CastHistory {
		item.URL = strings.TrimSpace(item.URL)
		if item.URL == "" {
			continue
		}
		if item.ID == "" {
			item.ID = CastHistoryID(item.URL)
		}
		if item.LastCastAt.IsZero() {
			item.LastCastAt = time.Now()
		}
		if item.Count <= 0 {
			item.Count = 1
		}
		replaced := false
		for idx := range s.data.CastHistory {
			if !castHistoryMatches(s.data.CastHistory[idx], item.ID) && s.data.CastHistory[idx].URL != item.URL {
				continue
			}
			if item.Count < s.data.CastHistory[idx].Count {
				item.Count = s.data.CastHistory[idx].Count
			}
			s.data.CastHistory[idx] = item
			replaced = true
			break
		}
		if !replaced {
			s.data.CastHistory = append([]CastHistoryItem{item}, s.data.CastHistory...)
		}
		summary.CastHistory++
	}

	for _, rule := range input.PlaybackRules {
		clean, err := sanitizePlaybackRule(rule)
		if err != nil {
			continue
		}
		if clean.UpdatedAt.IsZero() {
			clean.UpdatedAt = time.Now()
		}
		replaced := false
		for idx := range s.data.PlaybackRules {
			if s.data.PlaybackRules[idx].Site != clean.Site {
				continue
			}
			s.data.PlaybackRules[idx] = clean
			replaced = true
			break
		}
		if !replaced {
			s.data.PlaybackRules = append(s.data.PlaybackRules, clean)
		}
		summary.PlaybackRules++
	}

	if s.data.DisplayAliases == nil {
		s.data.DisplayAliases = map[string]string{}
	}
	for target, alias := range input.DisplayAliases {
		target = strings.TrimSpace(target)
		alias = strings.TrimSpace(alias)
		if target == "" || alias == "" {
			continue
		}
		s.data.DisplayAliases[target] = alias
		summary.DisplayAliases++
	}
	if mode := strings.ToLower(strings.TrimSpace(input.CastQueuePlaybackMode)); mode == "sequence" || mode == "repeat_one" || mode == "repeat_all" {
		s.data.CastQueuePlaybackMode = mode
		summary.PlaybackMode = 1
	}

	normalizeState(&s.data)
	return summary, s.persistLocked()
}

func (s *Store) nextLauncherOrderLocked() int {
	maxOrder := 0
	for _, launcher := range s.data.Launchers {
		if launcher.Order > maxOrder {
			maxOrder = launcher.Order
		}
	}
	return maxOrder + 10
}

func sortLaunchers(launchers []Launcher) {
	slices.SortFunc(launchers, func(a, b Launcher) int {
		if a.Order != b.Order {
			return a.Order - b.Order
		}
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
}

func sortCastHistory(items []CastHistoryItem) {
	slices.SortFunc(items, func(a, b CastHistoryItem) int {
		if !a.LastCastAt.Equal(b.LastCastAt) {
			if a.LastCastAt.After(b.LastCastAt) {
				return -1
			}
			return 1
		}
		switch {
		case a.Title < b.Title:
			return -1
		case a.Title > b.Title:
			return 1
		default:
			return 0
		}
	})
}

func sortCastFavorites(items []CastFavoriteItem) {
	slices.SortFunc(items, func(a, b CastFavoriteItem) int {
		aTime := castFavoriteSortTime(a)
		bTime := castFavoriteSortTime(b)
		if !aTime.Equal(bTime) {
			if aTime.After(bTime) {
				return -1
			}
			return 1
		}
		switch {
		case a.Title < b.Title:
			return -1
		case a.Title > b.Title:
			return 1
		default:
			return 0
		}
	})
}

func castFavoriteSortTime(item CastFavoriteItem) time.Time {
	if !item.LastUsedAt.IsZero() {
		return item.LastUsedAt
	}
	return item.SavedAt
}

func normalizeState(state *State) {
	state.CastQueuePlaybackMode = normalizeCastQueuePlaybackMode(state.CastQueuePlaybackMode)
	state.CastQueue = normalizeCastQueue(state.CastQueue)
	if len(state.Launchers) == 0 {
		state.Launchers = defaultState().Launchers
	}
	for idx := range state.Launchers {
		if state.Launchers[idx].Order <= 0 {
			state.Launchers[idx].Order = (idx + 1) * 10
		}
	}
	if len(state.TVProfiles) == 0 {
		state.TVProfiles = defaultState().TVProfiles
	}
	normalizeTVProfiles(state)
	ensureDefaultMacros(state)
	if state.PairedDevices == nil {
		state.PairedDevices = []PairedDevice{}
	}
	for idx := range state.PairedDevices {
		state.PairedDevices[idx].ID = DeviceID(state.PairedDevices[idx].Token)
	}
	if state.WakeTargets == nil {
		state.WakeTargets = []WakeTarget{}
	}
	for idx := range state.WakeTargets {
		if state.WakeTargets[idx].ID == "" {
			state.WakeTargets[idx].ID = WakeTargetID(state.WakeTargets[idx].MAC)
		}
		if state.WakeTargets[idx].Broadcast == "" {
			state.WakeTargets[idx].Broadcast = "255.255.255.255"
		}
		if state.WakeTargets[idx].Port == 0 {
			state.WakeTargets[idx].Port = 9
		}
	}
	if state.TrustedLAN == nil {
		state.TrustedLAN = boolPtr(true)
	}
	if state.CastHistory == nil {
		state.CastHistory = []CastHistoryItem{}
	}
	normalizedHistory := make([]CastHistoryItem, 0, len(state.CastHistory))
	seenHistory := map[string]bool{}
	for _, item := range state.CastHistory {
		item.URL = strings.TrimSpace(item.URL)
		if item.URL == "" {
			continue
		}
		if item.ID == "" {
			item.ID = CastHistoryID(item.URL)
		}
		if seenHistory[item.ID] {
			continue
		}
		if item.Count <= 0 {
			item.Count = 1
		}
		item.ResumeSeconds, item.DurationSeconds = normalizeCastResume(item.ResumeSeconds, item.DurationSeconds, false)
		if item.ResumeSeconds == 0 {
			item.ResumeUpdatedAt = time.Time{}
		}
		normalizedHistory = append(normalizedHistory, item)
		seenHistory[item.ID] = true
	}
	sortCastHistory(normalizedHistory)
	if len(normalizedHistory) > maxCastHistoryItems {
		normalizedHistory = normalizedHistory[:maxCastHistoryItems]
	}
	state.CastHistory = normalizedHistory
	if state.CastFavorites == nil {
		state.CastFavorites = []CastFavoriteItem{}
	}
	normalizedFavorites := make([]CastFavoriteItem, 0, len(state.CastFavorites))
	seenFavorites := map[string]bool{}
	for _, item := range state.CastFavorites {
		item.URL = strings.TrimSpace(item.URL)
		if item.URL == "" {
			continue
		}
		if item.ID == "" {
			item.ID = CastFavoriteID(item.URL)
		}
		if seenFavorites[item.ID] {
			continue
		}
		item.ResumeSeconds, item.DurationSeconds = normalizeCastResume(item.ResumeSeconds, item.DurationSeconds, false)
		if item.ResumeSeconds == 0 {
			item.ResumeUpdatedAt = time.Time{}
		}
		normalizedFavorites = append(normalizedFavorites, item)
		seenFavorites[item.ID] = true
	}
	sortCastFavorites(normalizedFavorites)
	if len(normalizedFavorites) > maxCastFavoriteItems {
		normalizedFavorites = normalizedFavorites[:maxCastFavoriteItems]
	}
	state.CastFavorites = normalizedFavorites
	if state.PlaybackRules == nil {
		state.PlaybackRules = []PlaybackRule{}
	}
	normalizedRules := make([]PlaybackRule, 0, len(state.PlaybackRules))
	seenRules := map[string]bool{}
	for _, rule := range state.PlaybackRules {
		clean, err := sanitizePlaybackRule(rule)
		if err != nil || seenRules[clean.Site] {
			continue
		}
		clean.UpdatedAt = rule.UpdatedAt
		if clean.UpdatedAt.IsZero() {
			clean.UpdatedAt = time.Now()
		}
		normalizedRules = append(normalizedRules, clean)
		seenRules[clean.Site] = true
	}
	sortPlaybackRules(normalizedRules)
	if len(normalizedRules) > maxPlaybackRules {
		normalizedRules = normalizedRules[:maxPlaybackRules]
	}
	state.PlaybackRules = normalizedRules
	if state.DisplayAliases == nil {
		state.DisplayAliases = map[string]string{}
	}
	normalizedAliases := map[string]string{}
	for rawTarget, rawAlias := range state.DisplayAliases {
		target := strings.TrimSpace(rawTarget)
		alias := strings.TrimSpace(rawAlias)
		if target == "" || alias == "" {
			continue
		}
		normalizedAliases[target] = alias
	}
	state.DisplayAliases = normalizedAliases
}

func defaultState() State {
	return State{
		PairedDevices:         []PairedDevice{},
		TrustedLAN:            boolPtr(true),
		WakeTargets:           []WakeTarget{},
		CastHistory:           []CastHistoryItem{},
		CastFavorites:         []CastFavoriteItem{},
		CastQueue:             []CastQueueItem{},
		PlaybackRules:         []PlaybackRule{},
		DisplayAliases:        map[string]string{},
		CastQueuePlaybackMode: "sequence",
		Launchers: []Launcher{
			{
				ID:          "bilibili",
				Name:        "Bilibili",
				Kind:        "url",
				Target:      "https://www.bilibili.com",
				Category:    "video",
				Description: "网页视频入口，适合 TV Mode。",
				Fullscreen:  true,
				Order:       10,
			},
			{
				ID:          "youtube",
				Name:        "YouTube",
				Kind:        "url",
				Target:      "https://www.youtube.com",
				Category:    "video",
				Description: "国际视频站点示例。",
				Fullscreen:  true,
				Order:       20,
			},
			{
				ID:          "netflix",
				Name:        "Netflix",
				Kind:        "url",
				Target:      "https://www.netflix.com",
				Category:    "video",
				Description: "流媒体示例入口。",
				Fullscreen:  true,
				Order:       30,
			},
			{
				ID:          "browser-home",
				Name:        "主页浏览器",
				Kind:        "url",
				Target:      "https://www.google.com",
				Category:    "utility",
				Description: "默认浏览器启动入口。",
				Fullscreen:  false,
				Order:       40,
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
		Macros: []Macro{
			{
				ID:          "macro-cinema",
				Name:        "观影模式",
				Description: "全屏后发送播放 / 暂停",
				Category:    "video",
				Icon:        "▶",
				Builtin:     true,
				Steps: []MacroStep{
					{Type: "shortcut", Action: "browser_fullscreen"},
					{Type: "media", Action: "play_pause", DelayMS: 180},
				},
			},
			{
				ID:          "macro-find-video",
				Name:        "找片模式",
				Description: "聚焦浏览器地址栏",
				Category:    "browser",
				Icon:        "◎",
				Builtin:     true,
				Steps: []MacroStep{
					{Type: "shortcut", Action: "browser_address"},
				},
			},
			{
				ID:          "macro-sleep-30",
				Name:        "睡前 30",
				Description: "降低亮度并设置 30 分钟关机",
				Category:    "system",
				Icon:        "30",
				Confirm:     true,
				Builtin:     true,
				Steps: []MacroStep{
					{Type: "system", Action: "brightness_set_25"},
					{Type: "system", Action: "shutdown_schedule_1800", DelayMS: 160},
				},
			},
			{
				ID:          "macro-bedtime",
				Name:        "临睡模式",
				Description: "调暗、降音量、30 分钟关机并关闭显示器",
				Category:    "system",
				Icon:        "☾",
				Confirm:     true,
				Builtin:     true,
				Steps: []MacroStep{
					{Type: "system", Action: "brightness_set_25"},
					{Type: "media", Action: "volume_down", DelayMS: 120},
					{Type: "media", Action: "volume_down", DelayMS: 120},
					{Type: "system", Action: "shutdown_schedule_1800", DelayMS: 160},
					{Type: "system", Action: "display_off", DelayMS: 180},
				},
			},
			{
				ID:          "macro-away",
				Name:        "离开屏幕",
				Description: "关闭显示器",
				Category:    "system",
				Icon:        "▭",
				Builtin:     true,
				Steps: []MacroStep{
					{Type: "system", Action: "display_off"},
				},
			},
		},
	}
}

func normalizeCastQueue(items []CastQueueItem) []CastQueueItem {
	if len(items) == 0 {
		return []CastQueueItem{}
	}
	now := time.Now()
	out := make([]CastQueueItem, 0, min(len(items), maxCastQueueItems))
	seenIDs := make(map[string]bool, len(items))
	seenURLs := make(map[string]bool, len(items))
	for _, item := range items {
		item.ID = strings.TrimSpace(item.ID)
		item.URL = strings.TrimSpace(item.URL)
		if item.ID == "" || item.URL == "" || seenIDs[item.ID] || seenURLs[item.URL] {
			continue
		}
		item.Title = strings.TrimSpace(item.Title)
		item.Source = strings.TrimSpace(item.Source)
		item.AddedBy = strings.TrimSpace(item.AddedBy)
		item.Mode = strings.TrimSpace(item.Mode)
		item.AudioDeviceID = strings.TrimSpace(item.AudioDeviceID)
		item.ReceiverDisplayID = strings.TrimSpace(item.ReceiverDisplayID)
		if math.IsNaN(item.StartTime) || math.IsInf(item.StartTime, 0) || item.StartTime < 0 {
			item.StartTime = 0
		}
		if item.AddedAt.IsZero() {
			item.AddedAt = now
		}
		out = append(out, item)
		seenIDs[item.ID] = true
		seenURLs[item.URL] = true
		if len(out) == maxCastQueueItems {
			break
		}
	}
	return out
}

func cloneCastQueue(items []CastQueueItem) []CastQueueItem {
	if len(items) == 0 {
		return []CastQueueItem{}
	}
	out := make([]CastQueueItem, len(items))
	copy(out, items)
	return out
}

func normalizeCastQueuePlaybackMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "repeat_one", "repeat_all":
		return strings.ToLower(strings.TrimSpace(mode))
	default:
		return "sequence"
	}
}

func normalizeTVProfiles(state *State) {
	launchers := map[string]Launcher{}
	for _, launcher := range state.Launchers {
		launchers[launcher.ID] = launcher
	}

	profilesByLauncher := map[string]TVProfile{}
	order := []string{}
	for _, profile := range state.TVProfiles {
		launcher, ok := launchers[profile.LauncherID]
		if !ok || !launcher.Fullscreen {
			continue
		}
		if _, exists := profilesByLauncher[profile.LauncherID]; exists {
			continue
		}
		if profile.ID == "" {
			profile.ID = "tv-" + profile.LauncherID
		}
		if profile.Name == "" {
			profile.Name = launcher.Name + " TV Mode"
		}
		if strings.TrimSpace(profile.FullscreenKey) == "" {
			profile.FullscreenKey = "f11"
		}
		profilesByLauncher[profile.LauncherID] = profile
		order = append(order, profile.LauncherID)
	}
	for _, launcher := range state.Launchers {
		if !launcher.Fullscreen {
			continue
		}
		if _, exists := profilesByLauncher[launcher.ID]; exists {
			continue
		}
		profilesByLauncher[launcher.ID] = TVProfile{
			ID:            "tv-" + launcher.ID,
			Name:          launcher.Name + " TV Mode",
			LauncherID:    launcher.ID,
			FullscreenKey: "f11",
		}
		order = append(order, launcher.ID)
	}
	state.TVProfiles = state.TVProfiles[:0]
	for _, launcherID := range order {
		state.TVProfiles = append(state.TVProfiles, profilesByLauncher[launcherID])
	}
	if state.TVProfiles == nil {
		state.TVProfiles = []TVProfile{}
	}
}

func ensureDefaultMacros(state *State) {
	defaults := defaultState().Macros
	if len(state.Macros) == 0 {
		state.Macros = defaults
		return
	}
	seen := map[string]bool{}
	for _, macro := range state.Macros {
		seen[macro.ID] = true
	}
	for _, macro := range defaults {
		if !seen[macro.ID] {
			state.Macros = append(state.Macros, macro)
		}
	}
}

func randomToken(bytesLen int) string {
	buffer := make([]byte, bytesLen)
	if _, err := rand.Read(buffer); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buffer)
}

func DeviceID(token string) string {
	sum := sha1.Sum([]byte(token))
	return "device-" + hex.EncodeToString(sum[:8])
}

func WakeTargetID(mac string) string {
	sum := sha1.Sum([]byte(strings.ToUpper(strings.TrimSpace(mac))))
	return "wake-" + hex.EncodeToString(sum[:8])
}

func CastHistoryID(rawURL string) string {
	sum := sha1.Sum([]byte(strings.TrimSpace(rawURL)))
	return "cast-" + hex.EncodeToString(sum[:8])
}

func CastFavoriteID(rawURL string) string {
	sum := sha1.Sum([]byte(strings.TrimSpace(rawURL)))
	return "castfav-" + hex.EncodeToString(sum[:8])
}

func pairedDeviceMatches(device PairedDevice, id string) bool {
	return id != "" && (id == device.ID || id == DeviceID(device.Token) || id == device.Token)
}

func wakeTargetMatches(target WakeTarget, id string) bool {
	return id != "" && (id == target.ID || id == WakeTargetID(target.MAC) || sameWakeMAC(id, target.MAC))
}

func castHistoryMatches(item CastHistoryItem, id string) bool {
	return id != "" && (id == item.ID || id == item.URL || id == CastHistoryID(item.URL))
}

func castFavoriteMatches(item CastFavoriteItem, id string) bool {
	return id != "" && (id == item.ID || id == item.URL || id == CastFavoriteID(item.URL))
}

func sameWakeMAC(a, b string) bool {
	normalize := func(value string) string {
		replacer := strings.NewReplacer(":", "", "-", "", ".", "")
		return strings.ToUpper(replacer.Replace(strings.TrimSpace(value)))
	}
	return normalize(a) != "" && normalize(a) == normalize(b)
}
