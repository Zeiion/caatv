package store

import (
	"errors"
	"slices"
	"strings"
	"time"
)

func (s *Store) PlaybackRules() []PlaybackRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := append([]PlaybackRule(nil), s.data.PlaybackRules...)
	sortPlaybackRules(out)
	return out
}

func (s *Store) FindPlaybackRule(site string) (PlaybackRule, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	site = normalizePlaybackRuleSite(site)
	for _, rule := range s.data.PlaybackRules {
		if rule.Site == site {
			return rule, true
		}
	}
	return PlaybackRule{}, false
}

func (s *Store) UpsertPlaybackRule(rule PlaybackRule) (PlaybackRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clean, err := sanitizePlaybackRule(rule)
	if err != nil {
		return PlaybackRule{}, err
	}
	clean.UpdatedAt = time.Now()
	for idx := range s.data.PlaybackRules {
		if s.data.PlaybackRules[idx].Site != clean.Site {
			continue
		}
		s.data.PlaybackRules[idx] = clean
		sortPlaybackRules(s.data.PlaybackRules)
		return clean, s.persistLocked()
	}
	s.data.PlaybackRules = append([]PlaybackRule{clean}, s.data.PlaybackRules...)
	sortPlaybackRules(s.data.PlaybackRules)
	if len(s.data.PlaybackRules) > maxPlaybackRules {
		s.data.PlaybackRules = s.data.PlaybackRules[:maxPlaybackRules]
	}
	return clean, s.persistLocked()
}

func (s *Store) DeletePlaybackRule(site string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	site = normalizePlaybackRuleSite(site)
	for idx := range s.data.PlaybackRules {
		if s.data.PlaybackRules[idx].Site != site {
			continue
		}
		s.data.PlaybackRules = append(s.data.PlaybackRules[:idx], s.data.PlaybackRules[idx+1:]...)
		return s.persistLocked()
	}
	return errors.New("播放规则不存在")
}

func sanitizePlaybackRule(rule PlaybackRule) (PlaybackRule, error) {
	rule.Site = normalizePlaybackRuleSite(rule.Site)
	rule.Label = strings.TrimSpace(rule.Label)
	rule.Captions = strings.ToLower(strings.TrimSpace(rule.Captions))
	rule.TargetDisplayID = strings.TrimSpace(rule.TargetDisplayID)
	if rule.Site == "" {
		return PlaybackRule{}, errors.New("站点不能为空")
	}
	if len([]rune(rule.Label)) > 40 {
		rule.Label = string([]rune(rule.Label)[:40])
	}
	if rule.PlaybackRate != 0 && (rule.PlaybackRate < 0.25 || rule.PlaybackRate > 4) {
		return PlaybackRule{}, errors.New("默认倍速必须在 0.25× 到 4× 之间")
	}
	if rule.Captions == "" {
		rule.Captions = "keep"
	}
	if rule.Captions != "keep" && rule.Captions != "on" && rule.Captions != "off" {
		return PlaybackRule{}, errors.New("字幕规则无效")
	}
	if len(rule.TargetDisplayID) > 160 {
		return PlaybackRule{}, errors.New("目标显示器无效")
	}
	return rule, nil
}

func normalizePlaybackRuleSite(site string) string {
	site = strings.ToLower(strings.TrimSpace(site))
	site = strings.TrimPrefix(site, "www.")
	if len(site) > 160 {
		site = site[:160]
	}
	return site
}

func sortPlaybackRules(rules []PlaybackRule) {
	slices.SortFunc(rules, func(a, b PlaybackRule) int {
		if a.UpdatedAt.After(b.UpdatedAt) {
			return -1
		}
		if a.UpdatedAt.Before(b.UpdatedAt) {
			return 1
		}
		return strings.Compare(a.Site, b.Site)
	})
}
