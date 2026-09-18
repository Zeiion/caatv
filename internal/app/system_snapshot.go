package app

import (
	"caatv/internal/control"
	"context"
	"errors"
	"net/http"
	"time"
)

func (a *App) audioRoutingSnapshot(parent context.Context) (control.AudioRoutingSnapshot, string) {
	executor, ok := a.executor.(control.AudioRoutingExecutor)
	if !ok {
		return control.AudioRoutingSnapshot{
			Devices: []control.AudioDeviceInfo{}, Applications: []control.AudioApplicationInfo{},
			Status: "当前平台不支持应用音频路由",
		}, ""
	}

	a.audioRoutingMu.Lock()
	audioRoutingTTL := 8 * time.Second
	if a.audioRoutingError != "" {
		audioRoutingTTL = 2 * time.Second
	}
	if !a.audioRoutingUpdated.IsZero() && time.Since(a.audioRoutingUpdated) < audioRoutingTTL {
		snapshot := cloneAudioRoutingSnapshot(a.audioRouting)
		errText := a.audioRoutingError
		a.audioRoutingMu.Unlock()
		return snapshot, errText
	}
	if a.audioRoutingFetching {
		snapshot := cloneAudioRoutingSnapshot(a.audioRouting)
		errText := a.audioRoutingError
		a.audioRoutingMu.Unlock()
		return snapshot, errText
	}
	a.audioRoutingFetching = true
	revision := a.audioRoutingRevision
	a.audioRoutingMu.Unlock()

	ctx, cancel := context.WithTimeout(parent, 4*time.Second)
	defer cancel()
	snapshot, err := executor.AudioRouting(ctx)
	errText := ""
	if err != nil {
		errText = err.Error()
	}

	a.audioRoutingMu.Lock()
	if revision != a.audioRoutingRevision {
		cached := cloneAudioRoutingSnapshot(a.audioRouting)
		currentError := a.audioRoutingError
		a.audioRoutingMu.Unlock()
		return cached, currentError
	}
	if err == nil {
		a.audioRouting = cloneAudioRoutingSnapshot(snapshot)
		a.audioRoutingUpdated = time.Now()
	} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil || parent.Err() != nil {
		a.audioRoutingUpdated = time.Time{}
	} else {
		a.audioRoutingUpdated = time.Now()
	}
	a.audioRoutingError = errText
	a.audioRoutingFetching = false
	cached := cloneAudioRoutingSnapshot(a.audioRouting)
	a.audioRoutingMu.Unlock()
	return cached, errText
}

func cloneAudioRoutingSnapshot(snapshot control.AudioRoutingSnapshot) control.AudioRoutingSnapshot {
	copy := snapshot
	copy.Devices = append([]control.AudioDeviceInfo(nil), snapshot.Devices...)
	copy.Applications = append([]control.AudioApplicationInfo(nil), snapshot.Applications...)
	if copy.Devices == nil {
		copy.Devices = []control.AudioDeviceInfo{}
	}
	if copy.Applications == nil {
		copy.Applications = []control.AudioApplicationInfo{}
	}
	return copy
}

func (a *App) invalidateAudioRouting() {
	a.audioRoutingMu.Lock()
	a.audioRoutingUpdated = time.Time{}
	a.audioRoutingFetching = false
	a.audioRoutingRevision++
	a.audioRoutingMu.Unlock()
}

func (a *App) handleAudioRouting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		if _, ok := a.requirePairedDevice(w, r); !ok {
			return
		}
	}
	snapshot, errText := a.audioRoutingSnapshot(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"audioRouting": snapshot, "audioRoutingError": errText})
}

func (a *App) runningApplicationsSnapshot(parent context.Context) ([]control.RunningApplicationInfo, string) {
	executor, ok := a.executor.(control.ApplicationManagerExecutor)
	if !ok {
		return []control.RunningApplicationInfo{}, "当前平台不支持应用管理"
	}

	a.applicationMu.Lock()
	ttl := 4 * time.Second
	if a.applicationError != "" {
		ttl = 2 * time.Second
	}
	if !a.applicationsUpdated.IsZero() && time.Since(a.applicationsUpdated) < ttl {
		applications := cloneRunningApplications(a.runningApplications)
		errText := a.applicationError
		a.applicationMu.Unlock()
		return applications, errText
	}
	if a.applicationsFetching {
		applications := cloneRunningApplications(a.runningApplications)
		errText := a.applicationError
		a.applicationMu.Unlock()
		return applications, errText
	}
	a.applicationsFetching = true
	a.applicationMu.Unlock()

	ctx, cancel := context.WithTimeout(parent, 1500*time.Millisecond)
	defer cancel()
	applications, err := executor.RunningApplications(ctx)
	errText := ""
	if err != nil {
		errText = err.Error()
	}

	a.applicationMu.Lock()
	if err == nil {
		a.runningApplications = cloneRunningApplications(applications)
		a.applicationsUpdated = time.Now()
	} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil || parent.Err() != nil {
		a.applicationsUpdated = time.Time{}
	} else {
		a.applicationsUpdated = time.Now()
	}
	a.applicationError = errText
	a.applicationsFetching = false
	cached := cloneRunningApplications(a.runningApplications)
	a.applicationMu.Unlock()
	return cached, errText
}

func cloneRunningApplications(applications []control.RunningApplicationInfo) []control.RunningApplicationInfo {
	cloned := append([]control.RunningApplicationInfo(nil), applications...)
	if cloned == nil {
		return []control.RunningApplicationInfo{}
	}
	for index := range cloned {
		cloned[index].WindowTitles = append([]string(nil), applications[index].WindowTitles...)
	}
	return cloned
}

func (a *App) invalidateRunningApplications() {
	a.applicationMu.Lock()
	a.applicationsUpdated = time.Time{}
	a.applicationMu.Unlock()
}

func (a *App) handleApplications(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		if _, ok := a.requirePairedDevice(w, r); !ok {
			return
		}
	}
	applications, errText := a.runningApplicationsSnapshot(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"runningApplications": applications, "applicationError": errText})
}
