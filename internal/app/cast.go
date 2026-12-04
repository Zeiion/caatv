package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	randv2 "math/rand/v2"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"caatv/internal/control"
	"caatv/internal/store"
)

type CastStatus struct {
	AudioGain           float64        `json:"audioGain,omitempty"`
	Bilibili            *bilibiliVideo `json:"bilibili,omitempty"`
	nvaSessionID        string
	nvaDeviceID         string
	danmakuHidden       bool
	overlayText         string
	overlayUntil        time.Time
	suppressAutoNext    bool
	Active              bool                `json:"active"`
	ID                  string              `json:"id,omitempty"`
	URL                 string              `json:"url,omitempty"`
	Title               string              `json:"title,omitempty"`
	Source              string              `json:"source,omitempty"`
	Mode                string              `json:"mode,omitempty"`
	Backend             string              `json:"backend,omitempty"`
	Status              string              `json:"status,omitempty"`
	Error               string              `json:"error,omitempty"`
	PositionSeconds     float64             `json:"positionSeconds,omitempty"`
	DurationSeconds     float64             `json:"durationSeconds,omitempty"`
	PlaybackRate        float64             `json:"playbackRate,omitempty"`
	AudioDeviceID       string              `json:"audioDeviceId,omitempty"`
	AudioDeviceName     string              `json:"audioDeviceName,omitempty"`
	ReceiverDisplayID   string              `json:"receiverDisplayId,omitempty"`
	ReceiverDisplayName string              `json:"receiverDisplayName,omitempty"`
	ReceiverUpdatedAt   time.Time           `json:"receiverUpdatedAt,omitempty"`
	CanPrevious         bool                `json:"canPrevious,omitempty"`
	StartedAt           time.Time           `json:"startedAt,omitempty"`
	UpdatedAt           time.Time           `json:"updatedAt,omitempty"`
	ReceiverURL         string              `json:"receiverURL,omitempty"`
	Command             string              `json:"command,omitempty"`
	CommandValue        float64             `json:"commandValue,omitempty"`
	CommandSeq          int                 `json:"commandSeq,omitempty"`
	QualityCode         int                 `json:"qualityCode,omitempty"`
	QualityLabel        string              `json:"qualityLabel,omitempty"`
	QualityOptions      []CastQualityOption `json:"qualityOptions,omitempty"`
	Recovery            *CastRecoveryInfo   `json:"recovery,omitempty"`
}

type CastQualityOption struct {
	Code  int    `json:"code"`
	Label string `json:"label"`
}

type CastRecoveryInfo struct {
	State              string     `json:"state"`
	Attempt            int        `json:"attempt,omitempty"`
	MaxAttempts        int        `json:"maxAttempts,omitempty"`
	Reason             string     `json:"reason,omitempty"`
	Message            string     `json:"message"`
	Advice             string     `json:"advice,omitempty"`
	Actor              string     `json:"actor,omitempty"`
	FailedTitle        string     `json:"failedTitle,omitempty"`
	SourceRefreshLabel string     `json:"sourceRefreshLabel,omitempty"`
	SourceRefreshState string     `json:"sourceRefreshState,omitempty"`
	NextAt             *time.Time `json:"nextAt,omitempty"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	ExpiresAt          *time.Time `json:"expiresAt,omitempty"`
	CanRetry           bool       `json:"canRetry,omitempty"`
	CanSkip            bool       `json:"canSkip,omitempty"`
	CanCancel          bool       `json:"canCancel,omitempty"`
}

const (
	maxCastQueueItems       = 24
	maxCastBackStackItems   = 24
	castFullscreenKey       = "f11"
	castReceiverStaleAfter  = 12 * time.Second
	castReceiverStartGrace  = 18 * time.Second
	castReceiverLostMessage = "投屏接收页心跳超时"

	// Receiver auto-recovery watchdog: how often it checks, how long a once-live
	// receiver may go silent before it is presumed dead, and the minimum gap
	// between relaunch attempts so a slow-to-start browser is not double-opened.
	castReceiverWatchInterval    = 5 * time.Second
	castReceiverRecoverAfter     = 20 * time.Second
	castReceiverRecoverCooldown  = 30 * time.Second
	castRecoveryMaxAttempts      = 2
	castRecoveryFirstDelay       = 2 * time.Second
	castRecoverySecondDelay      = 5 * time.Second
	castRecoverySkipDelay        = 5 * time.Second
	castRecoveryNoticeTTL        = 15 * time.Second
	castSourceRefreshTimeout     = 10 * time.Second
	castQueuePlaybackSequence    = "sequence"
	castQueuePlaybackRepeatOne   = "repeat_one"
	castQueuePlaybackRepeatAll   = "repeat_all"
	castRecoveryWaitingRetry     = "waiting_retry"
	castRecoveryRefreshingSource = "refreshing_source"
	castRecoveryRetrying         = "retrying"
	castRecoveryWaitingSkip      = "waiting_skip"
	castRecoveryFailed           = "failed"
	castRecoveryCancelled        = "cancelled"
	castRecoveryRecovered        = "recovered"
	castRecoverySkipped          = "skipped"
)

type castAutomaticTransition struct {
	Before   CastStatus
	Status   CastStatus
	Prepared preparedCastStart
	At       time.Time
}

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
	sourceRefresh     *castSourceRefreshSpec
	bilibili          *bilibiliVideo
}

type CastQueueResponse struct {
	Items                 []CastQueueItem  `json:"items"`
	Max                   int              `json:"max"`
	Revision              uint64           `json:"revision"`
	Persisted             bool             `json:"persisted"`
	LastChange            *CastQueueChange `json:"lastChange,omitempty"`
	PlaybackMode          string           `json:"playbackMode"`
	PlaybackModeLabel     string           `json:"playbackModeLabel"`
	PlaybackModeActor     string           `json:"playbackModeActor,omitempty"`
	PlaybackModeChangedAt time.Time        `json:"playbackModeChangedAt,omitempty"`
}

type CastQueueChange struct {
	Revision      uint64    `json:"revision"`
	Actor         string    `json:"actor"`
	Action        string    `json:"action"`
	ItemTitle     string    `json:"itemTitle,omitempty"`
	ChangedAt     time.Time `json:"changedAt"`
	UndoAvailable bool      `json:"undoAvailable"`
}

type castQueueUndoState struct {
	Revision uint64
	Items    []CastQueueItem
}

type CastQueuePlayResponse struct {
	Cast  CastStatus        `json:"cast"`
	Queue CastQueueResponse `json:"queue"`
}

type castStartRequest struct {
	nvaSessionID, nvaDeviceID string
	bilibili                  *bilibiliVideo
	expectedID                string
	URL                       string                 `json:"url"`
	Title                     string                 `json:"title"`
	Source                    string                 `json:"source"`
	Mode                      string                 `json:"mode"`
	AudioDeviceID             string                 `json:"audioDeviceId"`
	ReceiverDisplayID         string                 `json:"receiverDisplayId"`
	Container                 string                 `json:"container,omitempty"`
	Headers                   map[string]string      `json:"headers,omitempty"`
	StartTime                 *float64               `json:"startTime,omitempty"`
	QueuePosition             string                 `json:"queuePosition,omitempty"`
	Volume                    *float64               `json:"volume,omitempty"`
	Speed                     *float64               `json:"speed,omitempty"`
	SourceRefresh             *castSourceRefreshSpec `json:"-"`
}

type castQueueItemRequest struct {
	ID string `json:"id"`
}

type castQueueReorderRequest struct {
	IDs []string `json:"ids"`
}

type castQueueMoveRequest struct {
	ID     string `json:"id"`
	Action string `json:"action"`
	Index  *int   `json:"index,omitempty"`
}

type castQueueBatchRequest struct {
	IDs    []string `json:"ids"`
	Action string   `json:"action"`
}

type castQueueUndoRequest struct {
	Revision uint64 `json:"revision"`
}

type castQueuePlaybackModeRequest struct {
	Mode string `json:"mode"`
}

type castQueueDisplayRequest struct {
	ID                string `json:"id"`
	ReceiverDisplayID string `json:"receiverDisplayId"`
}

type castHistoryItemRequest struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type castControlRequest struct {
	Action   string  `json:"action"`
	Value    float64 `json:"value,omitempty"`
	TargetID string  `json:"targetId,omitempty"`
	Actor    string  `json:"-"`
}

type castReceiverUpdateRequest struct {
	ID              string   `json:"id,omitempty"`
	Status          string   `json:"status,omitempty"`
	Error           string   `json:"error,omitempty"`
	PositionSeconds *float64 `json:"positionSeconds,omitempty"`
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	PlaybackRate    *float64 `json:"playbackRate,omitempty"`
}

type castActor struct {
	Label string
	Token string
	Local bool
}

type preparedCastStart struct {
	bilibili          *bilibiliVideo
	URL               string
	Title             string
	Source            string
	Mode              string
	AudioDeviceID     string
	ReceiverDisplayID string
	Container         string
	Headers           map[string]string
	StartTime         float64
	Volume            *float64
	Speed             *float64
	SourceRefresh     *castSourceRefreshSpec
}

type castSourceRefreshSpec struct {
	Kind           string
	Label          string
	Params         map[string]string
	QualityCode    int
	QualityLabel   string
	QualityOptions []CastQualityOption
}

const (
	castSourceRefreshBilibiliNVA = "bilibili_nva"
	castSourceRefreshAvailable   = "available"
	castSourceRefreshing         = "refreshing"
	castSourceRefreshed          = "refreshed"
	castSourceRefreshFailed      = "failed"
)

func (a *App) handleCastStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.allowCastRead(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
		return
	}
	status := a.currentCastStatus()
	var overlay *bilibiliOverlay
	if remaining := time.Until(status.overlayUntil).Milliseconds(); status.Active && remaining > 0 && status.overlayText != "" {
		overlay = &bilibiliOverlay{Text: status.overlayText, RemainingMS: remaining}
	}
	writeJSON(w, http.StatusOK, struct {
		CastStatus
		Overlay *bilibiliOverlay `json:"bilibiliOverlay,omitempty"`
	}{status, overlay})
}

func (a *App) handleCastStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}

	var req castStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	status, err := a.startCast(r.Context(), req, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *App) handleCastQueue(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !a.allowCastRead(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
			return
		}
		writeJSON(w, http.StatusOK, a.currentCastQueue())
	case http.MethodPost:
		actor, ok := a.authorizeCastWrite(w, r)
		if !ok {
			return
		}
		var req castStartRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		queue, err := a.queueCast(req, actor.Label)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if actor.Token != "" {
			_ = a.store.TouchDevice(actor.Token)
		}
		writeJSON(w, http.StatusOK, queue)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleCastQueueRemove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	queue, err := a.removeQueuedCast(req.ID, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastQueuePlay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	response, err := a.playQueuedCast(r.Context(), req.ID, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *App) handleCastQueueNext(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	response, err := a.playQueuedCast(r.Context(), "", actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *App) handleCastQueueReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	queue, err := a.reorderCastQueue(req.IDs, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastQueueMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueMoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	queue, err := a.moveQueuedCast(req.ID, req.Action, req.Index, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastQueueBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	queue, err := a.batchQueuedCasts(req.IDs, req.Action, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastQueueShuffle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	queue, err := a.shuffleCastQueue(actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastQueueUndo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueUndoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	queue, err := a.undoCastQueue(req.Revision, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastQueuePlaybackMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueuePlaybackModeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	queue, err := a.setCastQueuePlaybackMode(req.Mode, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastQueueDisplay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueDisplayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	queue, err := a.updateQueuedCastDisplay(req.ID, req.ReceiverDisplayID, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastQueueClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	queue := a.clearCastQueue(actor.Label)
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *App) handleCastHistoryRemove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castHistoryItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	target := firstNonEmpty(strings.TrimSpace(req.ID), strings.TrimSpace(req.URL))
	history, err := a.store.RemoveCastHistory(target)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	a.logEvent("最近投屏已移除：%s", actor.Label)
	writeJSON(w, http.StatusOK, history)
}

func (a *App) handleCastHistoryClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	history, err := a.store.ClearCastHistory()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	a.logEvent("最近投屏已清空：%s", actor.Label)
	writeJSON(w, http.StatusOK, history)
}

func (a *App) handleCastHistoryDisplay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueDisplayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	receiverDisplayID := sanitizeCastTargetID(req.ReceiverDisplayID)
	if strings.TrimSpace(req.ReceiverDisplayID) != "" && receiverDisplayID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "投屏显示器无效"})
		return
	}
	history, err := a.store.UpdateCastHistoryDisplay(req.ID, receiverDisplayID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	a.logEvent("最近投屏目标屏已更新：%s -> %s", actor.Label, firstNonEmpty(receiverDisplayID, "自动"))
	writeJSON(w, http.StatusOK, history)
}

func (a *App) handleCastFavoriteSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	prepared, err := prepareCastStart(req, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	favorites, err := a.store.SaveCastFavorite(store.CastFavoriteItem{
		URL:               prepared.URL,
		Title:             prepared.Title,
		Source:            prepared.Source,
		Mode:              prepared.Mode,
		AudioDeviceID:     prepared.AudioDeviceID,
		ReceiverDisplayID: prepared.ReceiverDisplayID,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	a.logEvent("投屏收藏已保存：%s -> %s", actor.Label, prepared.Title)
	writeJSON(w, http.StatusOK, favorites)
}

func (a *App) handleCastFavoriteDisplay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castQueueDisplayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	receiverDisplayID := sanitizeCastTargetID(req.ReceiverDisplayID)
	if strings.TrimSpace(req.ReceiverDisplayID) != "" && receiverDisplayID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "投屏显示器无效"})
		return
	}
	favorites, err := a.store.UpdateCastFavoriteDisplay(req.ID, receiverDisplayID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	a.logEvent("投屏收藏目标屏已更新：%s -> %s", actor.Label, firstNonEmpty(receiverDisplayID, "自动"))
	writeJSON(w, http.StatusOK, favorites)
}

func (a *App) handleCastFavoriteRemove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req castHistoryItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	target := firstNonEmpty(strings.TrimSpace(req.ID), strings.TrimSpace(req.URL))
	favorites, err := a.store.RemoveCastFavorite(target)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	a.logEvent("投屏收藏已移除：%s", actor.Label)
	writeJSON(w, http.StatusOK, favorites)
}

func (a *App) handleCastFavoriteClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	favorites, err := a.store.ClearCastFavorites()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	a.logEvent("投屏收藏已清空：%s", actor.Label)
	writeJSON(w, http.StatusOK, favorites)
}

func (a *App) handleCastControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}

	var req castControlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	req.Actor = actor.Label
	timeout := 5 * time.Second
	if strings.EqualFold(strings.TrimSpace(req.Action), "set_quality") {
		timeout = 15 * time.Second
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	status, err := a.controlCast(ctx, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *App) handleCastReceiverUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLocalNetworkRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var req castReceiverUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	status, notifyAVTransport := a.updateCastFromReceiver(req)
	if notifyAVTransport {
		a.notifyDLNAEventSubscribers("AVTransport")
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *App) handleCastStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	status := a.stopCast(actor.Label)
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *App) handleCastCompatibilityInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, a.currentCastCompatibility())
}

func (a *App) handleCastCompatibilityAnnounce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	if err := a.announceSSDPAlive(actor.Label); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, a.currentCastCompatibility())
}

func (a *App) authorizeCastWrite(w http.ResponseWriter, r *http.Request) (castActor, bool) {
	if tokenFromRequest(r) != "" {
		device, ok := a.requirePairedDevice(w, r)
		if !ok {
			return castActor{}, false
		}
		if !a.assertControllable(w, device.Token) {
			return castActor{}, false
		}
		return castActor{Label: device.Label, Token: device.Token}, true
	}
	if isHostLocalRequest(r) {
		return castActor{Label: localCastActorLabel(r), Local: true}, true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return castActor{}, false
	}
	if !a.assertControllable(w, device.Token) {
		return castActor{}, false
	}
	return castActor{Label: device.Label, Token: device.Token}, true
}

func localCastActorLabel(r *http.Request) string {
	switch strings.ToLower(strings.TrimSpace(r.Header.Get("X-CAATV-Client"))) {
	case "host":
		return "Host Web"
	case "desktop":
		return "桌面端"
	default:
		return "桌面端"
	}
}

func (a *App) allowCastRead(r *http.Request) bool {
	if isLocalNetworkRequest(r) {
		return true
	}
	token := tokenFromRequest(r)
	if token == "" {
		return false
	}
	_, ok := a.store.ValidateToken(token)
	return ok
}

func (a *App) startCast(ctx context.Context, req castStartRequest, origin string) (CastStatus, error) {
	prepared, err := prepareCastStart(req, "CAATV Cast")
	if err != nil {
		return CastStatus{}, err
	}
	now := time.Now()

	a.castMu.Lock()
	before := a.castSession
	if req.expectedID != "" && (!before.Active || before.ID != req.expectedID) {
		a.castMu.Unlock()
		return CastStatus{}, errBilibiliCastChanged
	}
	status := a.startCastPreparedLocked(prepared, now, true)
	a.castSession.nvaSessionID, a.castSession.nvaDeviceID = req.nvaSessionID, req.nvaDeviceID
	a.castMu.Unlock()
	a.rememberCastProgress(before, false, true)
	a.logEvent("投屏开始：%s -> %s（%s）", origin, status.Title, status.Source)
	a.launchCastTargetIfNeeded(ctx, before, now, status, prepared)
	status = a.currentCastStatus()
	status = a.handoffStartedCastToDisplay(ctx, prepared.ReceiverDisplayID, status)
	a.rememberCastHistory(status, origin)
	a.notifyDLNAEventSubscribers("AVTransport")
	a.signalFCastState()
	return status, nil
}

func (a *App) startCastPreparedLocked(prepared preparedCastStart, now time.Time, rememberPrevious bool) CastStatus {
	a.stopCastRecoveryTimerLocked()
	nextSeq := a.castSession.CommandSeq + 1
	previousSessionID := a.castSession.ID
	sessionID := fmt.Sprintf("%d", now.UnixNano())
	if sessionID == a.castSession.ID {
		now = now.Add(time.Nanosecond)
		sessionID = fmt.Sprintf("%d", now.UnixNano())
	}
	if prepared.bilibili == nil {
		parsed, _ := url.Parse(prepared.URL)
		prepared.bilibili = bilibiliVideoFromURL(parsed)
		if prepared.bilibili != nil && prepared.Mode == "page" && prepared.StartTime == 0 {
			t, _ := strconv.ParseUint(parsed.Query().Get("t"), 10, 32)
			prepared.StartTime = clampSeconds(float64(t))
		}
	}
	receiverDisplayID := a.castSession.ReceiverDisplayID
	receiverDisplayName := a.castSession.ReceiverDisplayName
	if rememberPrevious {
		a.pushPreviousCastLocked(a.castSession, now)
	}
	qualityCode, qualityLabel, qualityOptions := castQualityStateFromRefresh(prepared.SourceRefresh)
	a.castSession = CastStatus{
		Bilibili:            prepared.bilibili,
		Active:              true,
		ID:                  sessionID,
		URL:                 prepared.URL,
		Title:               prepared.Title,
		Source:              prepared.Source,
		Mode:                prepared.Mode,
		AudioDeviceID:       prepared.AudioDeviceID,
		AudioDeviceName:     a.describeAudioDevice(prepared.AudioDeviceID),
		Status:              "loading",
		PositionSeconds:     prepared.StartTime,
		PlaybackRate:        valueOrZero(prepared.Speed),
		ReceiverDisplayID:   receiverDisplayID,
		ReceiverDisplayName: receiverDisplayName,
		StartedAt:           now,
		UpdatedAt:           now,
		ReceiverURL:         a.PrimaryRemoteURL() + "/cast",
		Command:             "load",
		CommandSeq:          nextSeq,
		QualityCode:         qualityCode,
		QualityLabel:        qualityLabel,
		QualityOptions:      qualityOptions,
	}
	a.castPrepared = clonePreparedCastStart(prepared)
	if previousSessionID != "" && previousSessionID != sessionID {
		a.failEndOfContentPlaybackTimer("cast", previousSessionID, "", "原投屏已切换，未影响新内容")
	}
	return a.castStatusResponseLocked()
}

func (a *App) pushPreviousCastLocked(status CastStatus, now time.Time) {
	if !status.Active || strings.TrimSpace(status.URL) == "" {
		return
	}
	item := CastQueueItem{
		ID:                newCastQueueItemID("previous-"),
		URL:               status.URL,
		Title:             status.Title,
		Source:            status.Source,
		Mode:              status.Mode,
		AudioDeviceID:     status.AudioDeviceID,
		ReceiverDisplayID: status.ReceiverDisplayID,
		StartTime:         status.PositionSeconds,
		AddedAt:           now,
		bilibili:          status.Bilibili,
		sourceRefresh:     a.sourceRefreshForStatusLocked(status),
	}
	filtered := a.castBackStack[:0]
	for _, existing := range a.castBackStack {
		if existing.URL != item.URL {
			filtered = append(filtered, existing)
		}
	}
	a.castBackStack = append(filtered, item)
	if len(a.castBackStack) > maxCastBackStackItems {
		a.castBackStack = a.castBackStack[len(a.castBackStack)-maxCastBackStackItems:]
	}
}

func (a *App) castStatusResponseLocked() CastStatus {
	status := a.castSession
	if len(status.QualityOptions) > 0 {
		status.QualityOptions = append([]CastQualityOption(nil), status.QualityOptions...)
	}
	status.ReceiverURL = a.PrimaryRemoteURL() + "/cast"
	status.CanPrevious = len(a.castBackStack) > 0
	if status.Recovery != nil {
		recovery := *status.Recovery
		if recovery.ExpiresAt != nil && time.Now().After(*recovery.ExpiresAt) {
			status.Recovery = nil
		} else {
			recovery.CanSkip = status.Active && len(a.castQueue) > 0 && castRecoveryAllowsManualAction(&recovery)
			status.Recovery = &recovery
		}
	}
	return status
}

func (a *App) controlCast(ctx context.Context, req castControlRequest) (CastStatus, error) {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		return CastStatus{}, errors.New("投屏动作不能为空")
	}
	if action == "stop" {
		if a.mpv != nil {
			a.mpv.Stop()
		}
		return a.stopCast("投屏控制"), nil
	}
	if action == "handoff_display" {
		return a.handoffCastToDisplay(ctx, req.TargetID)
	}
	if action == "retry_failed" {
		return a.retryFailedCast(ctx, firstNonEmpty(strings.TrimSpace(req.Actor), "控制设备"))
	}
	if action == "skip_failed" {
		return a.skipFailedCast(ctx, firstNonEmpty(strings.TrimSpace(req.Actor), "控制设备"), false)
	}
	if action == "cancel_recovery" {
		return a.cancelCastRecovery(firstNonEmpty(strings.TrimSpace(req.Actor), "控制设备"))
	}
	if action == "set_audio_device" {
		deviceID := sanitizeAudioDeviceID(req.TargetID)
		if strings.TrimSpace(req.TargetID) != "" && deviceID == "" {
			return CastStatus{}, errors.New("播放扬声器无效")
		}
		return a.switchCastAudioDevice(ctx, deviceID, firstNonEmpty(strings.TrimSpace(req.Actor), "控制设备"))
	}
	if action == "set_gain" {
		a.castMu.Lock()
		defer a.castMu.Unlock()
		session := &a.castSession
		if !session.Active || session.Backend != "mpv" || session.ID != req.TargetID || a.mpv == nil {
			return CastStatus{}, errors.New("当前投屏播放器已切换，请刷新后重试")
		}
		if err := a.mpv.setGain(session.ID, req.Value); err != nil {
			return CastStatus{}, err
		}
		session.AudioGain = req.Value
		return a.castStatusResponseLocked(), nil
	}
	if action == "set_quality" {
		return a.switchBilibiliCastQuality(ctx, int(req.Value), firstNonEmpty(strings.TrimSpace(req.Actor), "控制设备"))
	}
	if action == "queue_next" {
		response, err := a.playQueuedCast(ctx, "", "投屏控制")
		if err != nil {
			return CastStatus{}, err
		}
		return response.Cast, nil
	}
	if action == "previous" {
		return a.previousCast(ctx, "投屏控制")
	}

	a.castMu.Lock()
	if !a.castSession.Active {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前没有投屏内容")
	}
	a.castSession.CommandSeq++
	a.castSession.Command = action
	a.castSession.CommandValue = req.Value
	if action == "seek" {
		a.castSession.PositionSeconds = clampSeconds(req.Value)
	}
	if action == "set_speed" {
		a.castSession.PlaybackRate = clampCastPlaybackRate(req.Value)
	}
	a.castSession.Status = castStatusForAction(action, a.castSession.Status)
	a.castSession.UpdatedAt = time.Now()
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()
	if action == "pause" || action == "seek" {
		a.rememberCastProgress(status, false, true)
	}

	mpvCommandHandled := a.mpv != nil && a.mpv.Control(action, req.Value)
	browserCommandQueued := false
	if !mpvCommandHandled {
		browserCommandQueued = a.queueBrowserSourceCommand(action, req.Value, status)
	}
	if action == "open_external" {
		if err := a.openExternalCastTarget(ctx, status); err != nil {
			return CastStatus{}, err
		}
		a.logEvent("投屏网页外部打开：%s", status.Title)
	} else if !browserCommandQueued && !mpvCommandHandled {
		if action == "next_episode" {
			if response, err := a.playQueuedCast(ctx, "", "投屏控制"); err == nil {
				a.logEvent("投屏控制：%s", action)
				return response.Cast, nil
			}
		}
		if action == "prev_episode" && strings.EqualFold(status.Mode, "media") {
			previous, err := a.previousCast(ctx, "投屏控制")
			if err == nil {
				a.logEvent("投屏控制：%s", action)
				return previous, nil
			}
			a.logEvent("投屏上一集降级动作失败：%v", err)
		}
		if err := a.performCastFallbackControl(ctx, action); err != nil {
			a.logEvent("投屏控制降级动作失败：%s (%v)", action, err)
		}
	} else {
		a.logEvent("投屏浏览器助手命令：%s", action)
	}
	a.logEvent("投屏控制：%s", action)
	a.notifyDLNAEventSubscribers("AVTransport")
	if action == "volume_up" || action == "volume_down" || action == "mute" {
		a.applyRenderingControlAction(action)
		a.notifyDLNAEventSubscribers("RenderingControl")
	}
	if action == "set_volume" {
		a.renderingMu.Lock()
		a.renderingVolume = clampDLNAVolume(int(clampUnit(req.Value)*100 + 0.5))
		a.renderingMuted = a.renderingVolume == 0
		a.renderingMu.Unlock()
		a.notifyDLNAEventSubscribers("RenderingControl")
	}
	a.signalFCastState()
	return status, nil
}

func (a *App) switchCastAudioDevice(ctx context.Context, deviceID, actor string) (CastStatus, error) {
	a.castMu.RLock()
	session := a.castSession
	a.castMu.RUnlock()
	if !session.Active {
		return CastStatus{}, errors.New("当前没有投屏内容")
	}
	if !strings.EqualFold(session.Mode, "media") {
		return CastStatus{}, errors.New("网页投屏的声音由浏览器管理，不能在播放管理中切换")
	}
	if a.mpv == nil {
		return CastStatus{}, errors.New("未检测到 mpv，暂时不能为当前投屏指定扬声器")
	}
	if strings.EqualFold(session.Backend, "mpv") && a.mpv.ControlAudioDevice(deviceID) {
		a.castMu.Lock()
		if !a.castSession.Active || a.castSession.ID != session.ID {
			a.castMu.Unlock()
			return CastStatus{}, errors.New("投屏内容已变化，请重新选择扬声器")
		}
		a.castSession.AudioDeviceID = deviceID
		a.castSession.AudioDeviceName = a.describeAudioDevice(deviceID)
		a.castSession.UpdatedAt = time.Now()
		a.castPrepared.AudioDeviceID = deviceID
		status := a.castStatusResponseLocked()
		a.castMu.Unlock()
		a.logEvent("投屏扬声器已切换：%s（%s）", status.AudioDeviceName, actor)
		return status, nil
	}
	if deviceID == "" && !strings.EqualFold(session.Backend, "mpv") {
		a.castMu.Lock()
		if !a.castSession.Active || a.castSession.ID != session.ID {
			a.castMu.Unlock()
			return CastStatus{}, errors.New("投屏内容已变化，请重新选择扬声器")
		}
		a.castSession.AudioDeviceID = ""
		a.castSession.AudioDeviceName = a.describeAudioDevice("")
		a.castSession.UpdatedAt = time.Now()
		a.castPrepared.AudioDeviceID = ""
		status := a.castStatusResponseLocked()
		a.castMu.Unlock()
		return status, nil
	}
	if !a.mpv.Status().Available {
		return CastStatus{}, errors.New("未检测到可用的 mpv，无法切换当前投屏扬声器")
	}

	now := time.Now()
	a.castMu.Lock()
	if !a.castSession.Active || a.castSession.ID != session.ID {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("投屏内容已变化，请重新选择扬声器")
	}
	before := a.castSession
	position := a.castSession.PositionSeconds
	a.castSession.AudioDeviceID = deviceID
	a.castSession.AudioDeviceName = a.describeAudioDevice(deviceID)
	a.castSession.Status = "loading"
	a.castSession.Error = ""
	a.castSession.Recovery = nil
	a.castSession.CommandSeq++
	a.castSession.Command = "reload"
	a.castSession.CommandValue = position
	a.castSession.ReceiverUpdatedAt = now
	a.castSession.UpdatedAt = now
	prepared := a.preparedCastFromCurrentLocked(a.castSession, position)
	prepared.AudioDeviceID = deviceID
	a.castPrepared = clonePreparedCastStart(prepared)
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()
	a.logEvent("正在切换投屏扬声器：%s（%s）", status.AudioDeviceName, actor)
	return a.launchCastRetry(ctx, before, status, prepared), nil
}

func (a *App) applyRenderingControlAction(action string) {
	a.renderingMu.Lock()
	defer a.renderingMu.Unlock()
	switch action {
	case "volume_up":
		a.renderingVolume = clampDLNAVolume(a.renderingVolume + 8)
		if a.renderingVolume > 0 {
			a.renderingMuted = false
		}
	case "volume_down":
		a.renderingVolume = clampDLNAVolume(a.renderingVolume - 8)
		if a.renderingVolume > 0 {
			a.renderingMuted = false
		}
	case "mute":
		a.renderingMuted = !a.renderingMuted
	}
}

func (a *App) previousCast(ctx context.Context, origin string) (CastStatus, error) {
	a.castMu.Lock()
	if len(a.castBackStack) == 0 {
		if !a.castSession.Active {
			a.castMu.Unlock()
			return CastStatus{}, errors.New("当前没有上一条投屏")
		}
		a.castSession.CommandSeq++
		a.castSession.Command = "seek"
		a.castSession.CommandValue = 0
		a.castSession.PositionSeconds = 0
		a.castSession.Status = castStatusForAction("seek", a.castSession.Status)
		a.castSession.UpdatedAt = time.Now()
		status := a.castStatusResponseLocked()
		a.castMu.Unlock()
		browserCommandQueued := a.queueBrowserSourceCommand("seek", 0, status)
		if !browserCommandQueued {
			if err := a.performCastFallbackControl(ctx, "seek"); err != nil {
				a.logEvent("投屏上一条降级回到开头失败：%v", err)
			}
		}
		a.logEvent("投屏上一条：无历史，回到开头")
		a.notifyDLNAEventSubscribers("AVTransport")
		return status, nil
	}

	last := len(a.castBackStack) - 1
	item := a.castBackStack[last]
	a.castBackStack = a.castBackStack[:last]
	before := a.castSession
	now := time.Now()
	prepared := preparedCastFromQueueItem(item)
	status := a.startCastPreparedLocked(prepared, now, false)
	a.castMu.Unlock()
	a.rememberCastProgress(before, false, true)

	a.logEvent("投屏上一条：%s -> %s", origin, status.Title)
	a.launchCastTargetIfNeeded(ctx, before, now, status, prepared)
	status = a.currentCastStatus()
	status = a.handoffStartedCastToDisplay(ctx, item.ReceiverDisplayID, status)
	a.rememberCastHistory(status, origin)
	a.notifyDLNAEventSubscribers("AVTransport")
	return status, nil
}

func (a *App) handoffCastToDisplay(ctx context.Context, target string) (CastStatus, error) {
	target = sanitizeCastTargetID(target)
	if target == "" {
		return CastStatus{}, errors.New("投屏显示器不能为空")
	}

	a.castMu.RLock()
	active := a.castSession.Active
	a.castMu.RUnlock()
	if !active {
		return CastStatus{}, errors.New("当前没有投屏内容")
	}

	if err := a.executor.SystemCommand(ctx, "window_move_display_"+target); err != nil {
		return CastStatus{}, fmt.Errorf("移动投屏窗口失败：%w", err)
	}

	displayID, displayName := a.describeCastDisplayTarget(ctx, target)

	a.castMu.Lock()
	defer a.castMu.Unlock()
	if !a.castSession.Active {
		return CastStatus{}, errors.New("当前没有投屏内容")
	}
	a.castSession.CommandSeq++
	a.castSession.Command = "handoff_display"
	a.castSession.CommandValue = 0
	a.castSession.ReceiverDisplayID = displayID
	a.castSession.ReceiverDisplayName = displayName
	a.castSession.UpdatedAt = time.Now()
	a.logEvent("投屏移到显示器：%s", displayName)
	return a.castStatusResponseLocked(), nil
}

func (a *App) handoffStartedCastToDisplay(ctx context.Context, target string, fallback CastStatus) CastStatus {
	target = sanitizeCastTargetID(target)
	if target == "" {
		return fallback
	}
	status, err := a.handoffCastToDisplay(ctx, target)
	if err != nil {
		a.logger.Printf("cast receiver display handoff failed: %v", err)
		return fallback
	}
	return status
}

func (a *App) openExternalCastTarget(ctx context.Context, status CastStatus) error {
	if !status.Active || strings.TrimSpace(status.URL) == "" {
		return errors.New("当前没有可打开的投屏内容")
	}
	return a.executor.StartTVMode(ctx, store.Launcher{
		ID:       "cast-external",
		Name:     firstNonEmpty(strings.TrimSpace(status.Title), "CAATV Cast"),
		Kind:     "url",
		Target:   status.URL,
		Category: "cast",
	}, castFullscreenKey)
}

// launchCastTargetIfNeeded deliberately uses two delivery paths. Direct media
// URLs are played by the CAATV receiver, while normal web pages are opened by
// the desktop browser. Most video sites deny iframe embedding via CSP or
// X-Frame-Options, so treating a page URL like receiver media made the phone
// report success even though the TV had no usable picture.
func (a *App) launchCastTargetIfNeeded(ctx context.Context, before CastStatus, now time.Time, status CastStatus, prepared preparedCastStart) {
	if !strings.EqualFold(status.Mode, "media") {
		if before.Backend == "mpv" && a.mpv != nil {
			a.mpv.stopSession(before.ID)
		}
		if err := a.openExternalCastTarget(ctx, status); err != nil {
			a.logger.Printf("cast page launch failed: %v", err)
			a.setCastPlaybackFailure(status.ID, "无法打开投屏网页："+err.Error(), true)
			return
		}
		a.markCastLaunchRecovered(status.ID, "网页已重新打开")
		a.logEvent("投屏网页已交给桌面浏览器：%s", status.Title)
		return
	}
	if !shouldLaunchCastReceiver(before, now) {
		return
	}
	if a.mpv != nil {
		options := mpvPlayOptions{
			URL: status.URL, StartTime: prepared.StartTime, Volume: prepared.Volume,
			Speed: prepared.Speed, Headers: prepared.Headers, AudioDeviceID: prepared.AudioDeviceID,
		}
		if err := a.mpv.Start(status.ID, options); err == nil {
			a.castMu.Lock()
			if a.castSession.ID == status.ID {
				a.castSession.Backend = "mpv"
				a.castSession.ReceiverUpdatedAt = time.Now()
				a.castSession.UpdatedAt = a.castSession.ReceiverUpdatedAt
				status = a.castStatusResponseLocked()
			}
			a.castMu.Unlock()
			a.logEvent("投屏已交给 mpv：%s", status.Title)
			return
		} else {
			if prepared.AudioDeviceID != "" {
				a.setCastPlaybackFailure(status.ID, "指定扬声器播放需要可用的 mpv："+err.Error(), false)
				return
			}
			a.logger.Printf("mpv unavailable, falling back to HTML5 receiver: %v", err)
		}
	}
	if prepared.AudioDeviceID != "" {
		a.setCastPlaybackFailure(status.ID, "指定扬声器播放需要可用的 mpv", false)
		return
	}
	a.castMu.Lock()
	if a.castSession.ID == status.ID {
		a.castSession.Backend = "html5"
	}
	a.castMu.Unlock()
	if err := a.openCastReceiver(ctx, status); err != nil {
		a.logger.Printf("cast receiver launch failed: %v", err)
		a.setCastPlaybackFailure(status.ID, "无法打开投屏接收页："+err.Error(), true)
		return
	}
	a.logEvent("投屏接收页已拉起：%s", firstNonEmpty(status.ReceiverURL, a.PrimaryRemoteURL()+"/cast"))
}

func shouldLaunchCastReceiver(before CastStatus, now time.Time) bool {
	// HTML5 polls for new sessions; mpv is bound to one URL/session and must
	// be relaunched even when its previous heartbeat is still fresh.
	if strings.EqualFold(before.Backend, "mpv") {
		return true
	}
	if before.ReceiverUpdatedAt.IsZero() {
		return true
	}
	return now.Sub(before.ReceiverUpdatedAt) > castReceiverStaleAfter
}

// startCastReceiverWatchdog runs a background loop that relaunches the cast
// receiver when an active media cast stops sending heartbeats (e.g. the receiver
// window or browser crashed). Combined with the receiver's resume-on-load this
// makes playback recover on its own without the user re-casting.
func (a *App) startCastReceiverWatchdog() {
	go func() {
		ticker := time.NewTicker(castReceiverWatchInterval)
		defer ticker.Stop()
		for {
			select {
			case <-a.done:
				return
			case <-ticker.C:
				a.recoverCastReceiverIfNeeded(context.Background(), time.Now())
			}
		}
	}()
}

func (a *App) recoverCastReceiverIfNeeded(ctx context.Context, now time.Time) bool {
	a.castMu.Lock()
	status, ok := a.castReceiverRecoveryTargetLocked(now)
	if ok {
		a.castReceiverRelaunchAt = now
	}
	a.castMu.Unlock()
	if !ok {
		return false
	}
	if err := a.openCastReceiver(ctx, status); err != nil {
		a.logger.Printf("cast receiver auto-recover failed: %v", err)
		return false
	}
	a.logEvent("投屏接收页掉线，已自动重新拉起：%s", status.Title)
	return true
}

// castReceiverRecoveryTargetLocked decides whether the live media cast needs its
// receiver relaunched. It only acts on a receiver that was alive (heartbeat seen)
// and then went silent past the recovery threshold, with a cooldown between
// attempts. Casts that never reported a heartbeat are left to the start-grace
// error path so a slow first launch is not duplicated. Caller holds castMu.
func (a *App) castReceiverRecoveryTargetLocked(now time.Time) (CastStatus, bool) {
	session := a.castSession
	if !session.Active || !strings.EqualFold(session.Mode, "media") {
		return CastStatus{}, false
	}
	if strings.EqualFold(session.Backend, "mpv") {
		return CastStatus{}, false
	}
	if strings.EqualFold(session.Status, "ended") || strings.EqualFold(session.Status, "stopped") {
		return CastStatus{}, false
	}
	if session.ReceiverUpdatedAt.IsZero() || now.Sub(session.ReceiverUpdatedAt) <= castReceiverRecoverAfter {
		return CastStatus{}, false
	}
	if !a.castReceiverRelaunchAt.IsZero() && now.Sub(a.castReceiverRelaunchAt) < castReceiverRecoverCooldown {
		return CastStatus{}, false
	}
	return a.castStatusResponseLocked(), true
}

func (a *App) openCastReceiver(ctx context.Context, status CastStatus) error {
	receiverURL := strings.TrimSpace(status.ReceiverURL)
	if receiverURL == "" {
		receiverURL = a.PrimaryRemoteURL() + "/cast"
	}
	return a.executor.StartTVMode(ctx, store.Launcher{
		ID:       "cast-receiver",
		Name:     "CAATV Cast Receiver",
		Kind:     "url",
		Target:   receiverURL,
		Category: "cast",
	}, castFullscreenKey)
}

func (a *App) stopCastRecoveryTimerLocked() {
	if a.castRecoveryTimer == nil {
		return
	}
	a.castRecoveryTimer.Stop()
	a.castRecoveryTimer = nil
}

func (a *App) scheduleCastRecoveryLocked(sessionID, action string, attempt int, delay time.Duration) {
	a.stopCastRecoveryTimerLocked()
	a.castRecoveryTimer = time.AfterFunc(delay, func() {
		select {
		case <-a.done:
			return
		default:
		}
		switch action {
		case "retry":
			a.executeAutomaticCastRetry(sessionID, attempt)
		case "skip":
			_, _ = a.skipFailedCastForSession(context.Background(), "电脑自动恢复", true, sessionID)
		}
	})
}

func castRecoveryDelay(attempt int) time.Duration {
	if attempt <= 1 {
		return castRecoveryFirstDelay
	}
	return castRecoverySecondDelay
}

func castRecoveryTime(value time.Time) *time.Time {
	copy := value
	return &copy
}

func compactCastRecoveryReason(value string) string {
	value = strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if value == "" {
		return "媒体加载失败"
	}
	const maxRunes = 220
	runes := []rune(value)
	if len(runes) > maxRunes {
		value = string(runes[:maxRunes]) + "…"
	}
	return value
}

func castRecoveryAllowsManualAction(recovery *CastRecoveryInfo) bool {
	if recovery == nil {
		return false
	}
	switch recovery.State {
	case castRecoveryWaitingRetry, castRecoveryWaitingSkip, castRecoveryFailed, castRecoveryCancelled:
		return true
	default:
		return false
	}
}

func (a *App) castRecoverySourceMetadataLocked() (string, string, string) {
	refresh := a.sourceRefreshForStatusLocked(a.castSession)
	if refresh != nil {
		return refresh.Label, castSourceRefreshAvailable, "重试前会先向 Bilibili 获取新的临时播放地址"
	}
	return "", "", temporaryCastURLAdvice(a.castSession)
}

func temporaryCastURLAdvice(status CastStatus) string {
	parsed, err := url.Parse(strings.TrimSpace(status.URL))
	if err != nil {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	source := strings.ToLower(strings.TrimSpace(status.Source))
	isDLNA := strings.Contains(source, "dlna")
	isDouyin := strings.Contains(host, "douyin") || strings.Contains(host, "bytecdn") || parsed.Query().Get("dy_q") != ""
	isBilibili := strings.Contains(host, "bilivideo") || strings.Contains(host, "bilibili")
	if isDLNA && (isDouyin || isBilibili) {
		return "这是手机 App 下发的临时地址；若仍失败，请回到手机 App 重新投屏"
	}
	return ""
}

// noteCastPlaybackFailureLocked turns a backend error into one shared recovery
// plan. Repeated receiver heartbeats with the same error do not restart the
// countdown. Caller holds castMu.
func (a *App) noteCastPlaybackFailureLocked(now time.Time, reason string, retryable bool) {
	reason = compactCastRecoveryReason(reason)
	refreshLabel, refreshState, advice := a.castRecoverySourceMetadataLocked()
	current := a.castSession.Recovery
	if current != nil {
		switch current.State {
		case castRecoveryWaitingRetry, castRecoveryWaitingSkip, castRecoveryFailed, castRecoveryCancelled:
			current.Reason = reason
			current.Advice = advice
			current.SourceRefreshLabel = refreshLabel
			current.SourceRefreshState = refreshState
			current.CanSkip = len(a.castQueue) > 0
			return
		}
	}

	completedAttempts := 0
	if current != nil && current.State == castRecoveryRetrying {
		completedAttempts = current.Attempt
	}
	if retryable && completedAttempts < castRecoveryMaxAttempts {
		nextAttempt := completedAttempts + 1
		delay := castRecoveryDelay(nextAttempt)
		nextAt := now.Add(delay)
		a.castSession.Recovery = &CastRecoveryInfo{
			State:              castRecoveryWaitingRetry,
			Attempt:            nextAttempt,
			MaxAttempts:        castRecoveryMaxAttempts,
			Reason:             reason,
			Message:            fmt.Sprintf("播放失败，%d 秒后自动重试（%d/%d）", int(delay/time.Second), nextAttempt, castRecoveryMaxAttempts),
			Advice:             advice,
			Actor:              "电脑自动恢复",
			FailedTitle:        a.castSession.Title,
			SourceRefreshLabel: refreshLabel,
			SourceRefreshState: refreshState,
			NextAt:             castRecoveryTime(nextAt),
			UpdatedAt:          now,
			CanRetry:           true,
			CanSkip:            len(a.castQueue) > 0,
			CanCancel:          true,
		}
		a.scheduleCastRecoveryLocked(a.castSession.ID, "retry", nextAttempt, delay)
		return
	}

	if len(a.castQueue) > 0 {
		nextAt := now.Add(castRecoverySkipDelay)
		a.castSession.Recovery = &CastRecoveryInfo{
			State:              castRecoveryWaitingSkip,
			Attempt:            completedAttempts,
			MaxAttempts:        castRecoveryMaxAttempts,
			Reason:             reason,
			Message:            fmt.Sprintf("自动恢复仍失败，%d 秒后播放下一条", int(castRecoverySkipDelay/time.Second)),
			Advice:             advice,
			Actor:              "电脑自动恢复",
			FailedTitle:        a.castSession.Title,
			SourceRefreshLabel: refreshLabel,
			SourceRefreshState: refreshState,
			NextAt:             castRecoveryTime(nextAt),
			UpdatedAt:          now,
			CanRetry:           true,
			CanSkip:            true,
			CanCancel:          true,
		}
		a.scheduleCastRecoveryLocked(a.castSession.ID, "skip", completedAttempts, castRecoverySkipDelay)
		return
	}

	a.stopCastRecoveryTimerLocked()
	a.castSession.Recovery = &CastRecoveryInfo{
		State:              castRecoveryFailed,
		Attempt:            completedAttempts,
		MaxAttempts:        castRecoveryMaxAttempts,
		Reason:             reason,
		Message:            "播放未能恢复，待播队列为空",
		Advice:             advice,
		Actor:              "电脑自动恢复",
		FailedTitle:        a.castSession.Title,
		SourceRefreshLabel: refreshLabel,
		SourceRefreshState: refreshState,
		UpdatedAt:          now,
		CanRetry:           true,
	}
}

func (a *App) setCastPlaybackFailure(sessionID, reason string, retryable bool) CastStatus {
	now := time.Now()
	a.castMu.Lock()
	if !a.castSession.Active || (sessionID != "" && a.castSession.ID != sessionID) {
		status := a.castStatusResponseLocked()
		a.castMu.Unlock()
		return status
	}
	wasFailure := a.castSession.Status == "error" && a.castSession.Recovery != nil
	a.castSession.Status = "error"
	a.castSession.Error = compactCastRecoveryReason(reason)
	a.castSession.UpdatedAt = now
	a.noteCastPlaybackFailureLocked(now, a.castSession.Error, retryable)
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()
	if !wasFailure {
		a.logEvent("投屏播放失败：%s（%s）", firstNonEmpty(status.Title, "未命名内容"), status.Error)
	}
	a.notifyDLNAEventSubscribers("AVTransport")
	a.signalFCastState()
	return status
}

func (a *App) markCastLaunchRecovered(sessionID, message string) {
	now := time.Now()
	a.castMu.Lock()
	if a.castSession.Active && a.castSession.ID == sessionID {
		a.markCastPlaybackRecoveredLocked(now, message)
	}
	a.castMu.Unlock()
}

func (a *App) markCastPlaybackRecoveredLocked(now time.Time, message string) {
	recovery := a.castSession.Recovery
	if recovery == nil {
		return
	}
	switch recovery.State {
	case castRecoveryWaitingRetry, castRecoveryRetrying, castRecoveryWaitingSkip, castRecoveryFailed:
	default:
		return
	}
	a.stopCastRecoveryTimerLocked()
	expiresAt := now.Add(castRecoveryNoticeTTL)
	recovery.State = castRecoveryRecovered
	recovery.Message = firstNonEmpty(strings.TrimSpace(message), "播放已恢复")
	if recovery.SourceRefreshState == castSourceRefreshed {
		recovery.Message = "播放地址已更新，播放已恢复"
	}
	recovery.NextAt = nil
	recovery.UpdatedAt = now
	recovery.ExpiresAt = castRecoveryTime(expiresAt)
	recovery.CanRetry = false
	recovery.CanSkip = false
	recovery.CanCancel = false
}

func (a *App) beginCastRetryLocked(now time.Time, attempt int, actor string) (CastStatus, CastStatus, preparedCastStart) {
	a.stopCastRecoveryTimerLocked()
	before := a.castSession
	prepared := a.preparedCastFromCurrentLocked(before, before.PositionSeconds)
	prepared.StartTime = before.PositionSeconds
	a.castPrepared = clonePreparedCastStart(prepared)
	reason := before.Error
	advice := ""
	refreshLabel := ""
	refreshState := ""
	if before.Recovery != nil {
		reason = firstNonEmpty(before.Recovery.Reason, reason)
		advice = before.Recovery.Advice
		refreshLabel = before.Recovery.SourceRefreshLabel
		refreshState = before.Recovery.SourceRefreshState
	}
	message := "正在按要求重试"
	if attempt > 0 {
		message = fmt.Sprintf("正在自动重试（%d/%d）", attempt, castRecoveryMaxAttempts)
	}
	a.castSession.Status = "loading"
	a.castSession.Error = ""
	a.castSession.CommandSeq++
	a.castSession.Command = "reload"
	a.castSession.CommandValue = prepared.StartTime
	a.castSession.ReceiverUpdatedAt = now
	a.castSession.UpdatedAt = now
	a.castSession.Recovery = &CastRecoveryInfo{
		State:              castRecoveryRetrying,
		Attempt:            attempt,
		MaxAttempts:        castRecoveryMaxAttempts,
		Reason:             compactCastRecoveryReason(reason),
		Message:            message,
		Advice:             advice,
		Actor:              actor,
		FailedTitle:        before.Title,
		SourceRefreshLabel: refreshLabel,
		SourceRefreshState: refreshState,
		UpdatedAt:          now,
	}
	return before, a.castStatusResponseLocked(), prepared
}

func (a *App) beginCastSourceRefreshLocked(now time.Time, attempt int, actor string) (CastStatus, *castSourceRefreshSpec, bool) {
	prepared := a.preparedCastFromCurrentLocked(a.castSession, a.castSession.PositionSeconds)
	refresh := cloneCastSourceRefresh(prepared.SourceRefresh)
	if refresh == nil || refresh.Kind != castSourceRefreshBilibiliNVA {
		return CastStatus{}, nil, false
	}
	a.stopCastRecoveryTimerLocked()
	reason := a.castSession.Error
	if a.castSession.Recovery != nil {
		reason = firstNonEmpty(a.castSession.Recovery.Reason, reason)
	}
	a.castSession.Status = "loading"
	a.castSession.Error = ""
	a.castSession.ReceiverUpdatedAt = now
	a.castSession.UpdatedAt = now
	a.castSession.Recovery = &CastRecoveryInfo{
		State:              castRecoveryRefreshingSource,
		Attempt:            attempt,
		MaxAttempts:        castRecoveryMaxAttempts,
		Reason:             compactCastRecoveryReason(reason),
		Message:            "正在向 Bilibili 获取新的播放地址",
		Advice:             "刷新期间保持当前内容和待播队列不变",
		Actor:              actor,
		FailedTitle:        a.castSession.Title,
		SourceRefreshLabel: refresh.Label,
		SourceRefreshState: castSourceRefreshing,
		UpdatedAt:          now,
	}
	return a.castStatusResponseLocked(), refresh, true
}

func (a *App) completeCastSourceRefreshAndRetry(sessionID string, attempt int, actor string, refresh *castSourceRefreshSpec) {
	ctx, cancel := context.WithTimeout(context.Background(), castSourceRefreshTimeout)
	defer cancel()
	a.castMu.RLock()
	title := a.castSession.Title
	a.castMu.RUnlock()
	refreshedURL, refreshErr := a.refreshCastSource(ctx, refresh, title)

	now := time.Now()
	a.castMu.Lock()
	recovery := a.castSession.Recovery
	if !a.castSession.Active || a.castSession.ID != sessionID || recovery == nil || recovery.State != castRecoveryRefreshingSource || recovery.Attempt != attempt {
		a.castMu.Unlock()
		return
	}
	if refreshErr == nil {
		a.castSession.URL = refreshedURL
		a.castPrepared.URL = refreshedURL
		a.castPrepared.SourceRefresh = cloneCastSourceRefresh(refresh)
		a.castSession.QualityCode, a.castSession.QualityLabel, a.castSession.QualityOptions = castQualityStateFromRefresh(refresh)
	}
	before, status, prepared := a.beginCastRetryLocked(now, attempt, actor)
	if current := a.castSession.Recovery; current != nil {
		current.SourceRefreshLabel = refresh.Label
		current.Advice = "已向 Bilibili 请求新的临时播放地址"
		if refreshErr == nil {
			current.SourceRefreshState = castSourceRefreshed
			current.Message = "Bilibili 播放地址已更新，正在重试"
		} else {
			current.SourceRefreshState = castSourceRefreshFailed
			current.Message = "Bilibili 地址刷新失败，正在用原地址重试"
			current.Advice = "若仍失败，请回到手机 Bilibili 重新投屏"
		}
		status = a.castStatusResponseLocked()
	}
	a.castMu.Unlock()
	if refreshErr == nil {
		a.logEvent("投屏播放地址已刷新：%s（%s）", status.Title, refresh.Label)
	} else {
		a.logEvent("投屏播放地址刷新失败：%s（%v）", status.Title, refreshErr)
	}
	a.launchCastRetry(context.Background(), before, status, prepared)
}

func (a *App) launchCastRetry(ctx context.Context, before, status CastStatus, prepared preparedCastStart) CastStatus {
	now := status.UpdatedAt
	if now.IsZero() {
		now = time.Now()
	}
	a.launchCastTargetIfNeeded(ctx, CastStatus{}, now, status, prepared)
	result := a.currentCastStatus()
	result = a.handoffStartedCastToDisplay(ctx, prepared.ReceiverDisplayID, result)
	a.notifyDLNAEventSubscribers("AVTransport")
	a.signalFCastState()
	_ = before
	return result
}

func (a *App) executeAutomaticCastRetry(sessionID string, attempt int) bool {
	now := time.Now()
	a.castMu.Lock()
	recovery := a.castSession.Recovery
	if !a.castSession.Active || a.castSession.ID != sessionID || recovery == nil || recovery.State != castRecoveryWaitingRetry || recovery.Attempt != attempt {
		a.castMu.Unlock()
		return false
	}
	if status, refresh, ok := a.beginCastSourceRefreshLocked(now, attempt, "电脑自动恢复"); ok {
		a.castMu.Unlock()
		a.logEvent("投屏自动换新地址：%s（%d/%d）", status.Title, attempt, castRecoveryMaxAttempts)
		a.notifyDLNAEventSubscribers("AVTransport")
		a.signalFCastState()
		go a.completeCastSourceRefreshAndRetry(sessionID, attempt, "电脑自动恢复", refresh)
		return true
	}
	before, status, prepared := a.beginCastRetryLocked(now, attempt, "电脑自动恢复")
	a.castMu.Unlock()
	a.logEvent("投屏自动重试：%s（%d/%d）", status.Title, attempt, castRecoveryMaxAttempts)
	a.launchCastRetry(context.Background(), before, status, prepared)
	return true
}

func (a *App) retryFailedCast(ctx context.Context, actor string) (CastStatus, error) {
	now := time.Now()
	a.castMu.Lock()
	health := withReceiverHealth(a.castSession, now)
	if !a.castSession.Active || (health.Status != "error" && !castRecoveryAllowsManualAction(a.castSession.Recovery)) {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前内容没有需要重试的播放错误")
	}
	if a.castSession.Error == "" {
		a.castSession.Error = health.Error
	}
	sessionID := a.castSession.ID
	if status, refresh, ok := a.beginCastSourceRefreshLocked(now, 0, actor); ok {
		a.castMu.Unlock()
		a.logEvent("投屏手动换新地址：%s -> %s", actor, status.Title)
		a.notifyDLNAEventSubscribers("AVTransport")
		a.signalFCastState()
		go a.completeCastSourceRefreshAndRetry(sessionID, 0, actor, refresh)
		return status, nil
	}
	before, status, prepared := a.beginCastRetryLocked(now, 0, actor)
	a.castMu.Unlock()
	a.logEvent("投屏手动重试：%s -> %s", actor, status.Title)
	return a.launchCastRetry(ctx, before, status, prepared), nil
}

func (a *App) skipFailedCast(ctx context.Context, actor string, automatic bool) (CastStatus, error) {
	return a.skipFailedCastForSession(ctx, actor, automatic, "")
}

func (a *App) skipFailedCastForSession(ctx context.Context, actor string, automatic bool, expectedSessionID string) (CastStatus, error) {
	now := time.Now()
	a.castMu.Lock()
	health := withReceiverHealth(a.castSession, now)
	if !a.castSession.Active || (expectedSessionID != "" && a.castSession.ID != expectedSessionID) {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("失败的播放会话已变化")
	}
	if health.Status != "error" && !castRecoveryAllowsManualAction(a.castSession.Recovery) {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前内容没有需要跳过的播放错误")
	}
	if len(a.castQueue) == 0 {
		if recovery := a.castSession.Recovery; recovery != nil && recovery.State == castRecoveryWaitingSkip {
			a.stopCastRecoveryTimerLocked()
			recovery.State = castRecoveryFailed
			recovery.Message = "播放未能恢复，待播队列为空"
			recovery.NextAt = nil
			recovery.UpdatedAt = now
			recovery.CanCancel = false
			recovery.CanSkip = false
		}
		a.castMu.Unlock()
		return CastStatus{}, errors.New("待播队列为空，无法跳过")
	}

	beforeQueue := cloneCastQueue(a.castQueue)
	failed := a.castSession
	reason := firstNonEmpty(health.Error, failed.Error, "媒体加载失败")
	if failed.Recovery != nil {
		reason = firstNonEmpty(failed.Recovery.Reason, reason)
	}
	next := a.popQueuedCastLocked(0)
	prepared := preparedCastFromQueueItem(next)
	status := a.startCastPreparedLocked(prepared, now, false)
	expiresAt := now.Add(castRecoveryNoticeTTL)
	message := fmt.Sprintf("已跳过“%s”，继续播放下一条", firstNonEmpty(failed.Title, "失败内容"))
	a.castSession.Recovery = &CastRecoveryInfo{
		State:       castRecoverySkipped,
		Attempt:     castRecoveryMaxAttempts,
		MaxAttempts: castRecoveryMaxAttempts,
		Reason:      compactCastRecoveryReason(reason),
		Message:     message,
		Actor:       actor,
		FailedTitle: failed.Title,
		UpdatedAt:   now,
		ExpiresAt:   castRecoveryTime(expiresAt),
	}
	action := "播放失败，手动跳过"
	if automatic {
		action = "播放失败，自动跳过"
	}
	a.recordCastQueueChangeLocked(beforeQueue, actor, action, firstNonEmpty(failed.Title, failed.URL), false)
	status = a.castStatusResponseLocked()
	a.castMu.Unlock()

	a.rememberCastProgress(failed, false, true)
	a.logEvent("投屏播放失败已跳过：%s -> %s（%s）", firstNonEmpty(failed.Title, failed.URL), status.Title, actor)
	a.launchCastTargetIfNeeded(ctx, CastStatus{}, now, status, prepared)
	status = a.currentCastStatus()
	status = a.handoffStartedCastToDisplay(ctx, prepared.ReceiverDisplayID, status)
	a.rememberCastHistory(status, actor)
	a.notifyDLNAEventSubscribers("AVTransport")
	a.signalFCastState()
	return status, nil
}

func (a *App) cancelCastRecovery(actor string) (CastStatus, error) {
	now := time.Now()
	a.castMu.Lock()
	recovery := a.castSession.Recovery
	if recovery == nil || (recovery.State != castRecoveryWaitingRetry && recovery.State != castRecoveryWaitingSkip) {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前没有等待中的自动恢复")
	}
	a.stopCastRecoveryTimerLocked()
	recovery.State = castRecoveryCancelled
	recovery.Message = "已停止自动处理，可手动重试或跳过"
	recovery.Actor = actor
	recovery.NextAt = nil
	recovery.UpdatedAt = now
	recovery.CanRetry = true
	recovery.CanSkip = len(a.castQueue) > 0
	recovery.CanCancel = false
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()
	a.logEvent("投屏自动恢复已停止：%s -> %s", actor, status.Title)
	return status, nil
}

func (a *App) updateCastFromReceiver(req castReceiverUpdateRequest) (CastStatus, bool) {
	a.castMu.Lock()
	if !a.castSession.Active {
		if strings.EqualFold(strings.TrimSpace(req.Status), "idle") {
			a.castSession.Status = "idle"
			a.castSession.ReceiverUpdatedAt = time.Now()
			a.castSession.ReceiverURL = a.PrimaryRemoteURL() + "/cast"
			a.castSession.UpdatedAt = a.castSession.ReceiverUpdatedAt
		}
		response := a.castStatusResponseLocked()
		a.castMu.Unlock()
		return response, false
	}
	if req.ID != "" && req.ID != a.castSession.ID {
		response := a.castStatusResponseLocked()
		a.castMu.Unlock()
		return response, false
	}

	before := a.castSession
	now := time.Now()
	status := sanitizeCastStatus(req.Status)
	if status != "" {
		a.castSession.Status = status
	}
	a.castSession.Error = strings.TrimSpace(req.Error)
	if req.PositionSeconds != nil {
		a.castSession.PositionSeconds = clampSeconds(*req.PositionSeconds)
	}
	if req.DurationSeconds != nil && *req.DurationSeconds > 0 {
		a.castSession.DurationSeconds = clampSeconds(*req.DurationSeconds)
	}
	if req.PlaybackRate != nil {
		a.castSession.PlaybackRate = clampCastPlaybackRate(*req.PlaybackRate)
	}
	if a.castSession.DurationSeconds > 0 && a.castSession.PositionSeconds > a.castSession.DurationSeconds {
		a.castSession.PositionSeconds = a.castSession.DurationSeconds
	}
	a.castSession.UpdatedAt = now
	a.castSession.ReceiverUpdatedAt = a.castSession.UpdatedAt
	failureBegan := false
	if status == "error" {
		failureBegan = before.Status != "error" || before.Recovery == nil || before.Recovery.State == castRecoveryRetrying
		a.noteCastPlaybackFailureLocked(now, a.castSession.Error, true)
	} else if status == "playing" || status == "loaded" {
		a.markCastPlaybackRecoveredLocked(now, "播放已恢复")
	}
	progressStatus := a.castSession
	progressCompleted := status == "ended"
	forceProgress := progressCompleted || status == "paused" || status == "stopped"
	if status == "stopped" && strings.EqualFold(a.castSession.Mode, "media") {
		a.stopCastRecoveryTimerLocked()
		a.castSession.Active = false
		a.castSession.Error = firstNonEmpty(a.castSession.Error, "投屏接收页已关闭")
		a.castSession.CommandSeq++
		a.castSession.Command = "stop"
	}
	var transition *castAutomaticTransition
	holdAtEnd := status == "ended" && a.completeEndOfContentPlaybackTimer("cast", a.castSession.ID, "")
	if holdAtEnd {
		a.castSession.suppressAutoNext = true
		a.castSession.Active = false
		a.castSession.CommandSeq++
		a.castSession.Command = "stop"
	} else if status == "ended" {
		transition = a.advanceCastAtEndLocked(time.Now())
		if transition == nil && strings.EqualFold(a.castSession.Mode, "media") {
			a.castSession.Active = false
			a.castSession.CommandSeq++
			a.castSession.Command = "stop"
		}
	}
	response := a.castStatusResponseLocked()
	notify := castReceiverUpdateShouldNotifyAVTransport(before, a.castSession)
	a.castMu.Unlock()
	a.rememberCastProgress(progressStatus, progressCompleted, forceProgress)
	if failureBegan {
		a.logEvent("投屏播放失败：%s（%s）", firstNonEmpty(before.Title, "未命名内容"), compactCastRecoveryReason(req.Error))
	}
	if transition != nil {
		response = a.completeAutomaticCastTransition(*transition)
	}
	return response, notify
}

func (a *App) advanceCastAtEndLocked(now time.Time) *castAutomaticTransition {
	before := a.castSession
	mode := normalizeCastQueuePlaybackMode(a.castQueuePlaybackMode)
	prepared := a.preparedCastFromCurrentLocked(before, 0)
	rememberPrevious := false

	if mode != castQueuePlaybackRepeatOne {
		if len(a.castQueue) == 0 {
			if mode != castQueuePlaybackRepeatAll {
				return nil
			}
		} else {
			beforeQueue := cloneCastQueue(a.castQueue)
			next := a.popQueuedCastLocked(0)
			prepared = preparedCastFromQueueItem(next)
			rememberPrevious = true
			if mode == castQueuePlaybackRepeatAll {
				a.appendFinishedCastForLoopLocked(before, prepared.URL, now)
			}
			a.recordCastQueueChangeLocked(beforeQueue, "电脑", castAutomaticQueueAction(mode), firstNonEmpty(next.Title, next.URL), false)
		}
	}

	status := a.startCastPreparedLocked(prepared, now, rememberPrevious)
	a.logEvent("投屏结束推进：%s -> %s（%s）", before.Title, status.Title, castQueuePlaybackModeLabel(mode))
	return &castAutomaticTransition{Before: before, Status: status, Prepared: prepared, At: now}
}

func (a *App) completeAutomaticCastTransition(transition castAutomaticTransition) CastStatus {
	launchBefore := transition.Before
	if strings.EqualFold(transition.Before.Backend, "mpv") || strings.EqualFold(transition.Before.Mode, "page") {
		launchBefore = CastStatus{}
	}
	a.launchCastTargetIfNeeded(context.Background(), launchBefore, transition.At, transition.Status, transition.Prepared)
	status := a.currentCastStatus()
	status = a.handoffStartedCastToDisplay(context.Background(), transition.Prepared.ReceiverDisplayID, status)
	a.rememberCastHistory(status, "自动播放")
	a.signalFCastState()
	return status
}

func preparedCastFromStatus(status CastStatus, startTime float64) preparedCastStart {
	return preparedCastStart{
		bilibili:          status.Bilibili,
		URL:               status.URL,
		Title:             status.Title,
		Source:            status.Source,
		Mode:              status.Mode,
		AudioDeviceID:     status.AudioDeviceID,
		ReceiverDisplayID: status.ReceiverDisplayID,
		StartTime:         startTime,
	}
}

func (a *App) preparedCastFromCurrentLocked(status CastStatus, startTime float64) preparedCastStart {
	if a.castPrepared.URL == status.URL && a.castPrepared.URL != "" {
		prepared := clonePreparedCastStart(a.castPrepared)
		prepared.Title = status.Title
		prepared.Source = status.Source
		prepared.Mode = status.Mode
		prepared.AudioDeviceID = status.AudioDeviceID
		prepared.ReceiverDisplayID = status.ReceiverDisplayID
		prepared.StartTime = startTime
		return prepared
	}
	return preparedCastFromStatus(status, startTime)
}

func preparedCastFromQueueItem(item CastQueueItem) preparedCastStart {
	return preparedCastStart{
		bilibili:          item.bilibili,
		URL:               item.URL,
		Title:             item.Title,
		Source:            item.Source,
		Mode:              item.Mode,
		AudioDeviceID:     item.AudioDeviceID,
		ReceiverDisplayID: item.ReceiverDisplayID,
		StartTime:         item.StartTime,
		SourceRefresh:     cloneCastSourceRefresh(item.sourceRefresh),
	}
}

func castAutomaticQueueAction(mode string) string {
	if mode == castQueuePlaybackRepeatAll {
		return "列表循环下一条"
	}
	return "自动播放下一条"
}

func (a *App) appendFinishedCastForLoopLocked(status CastStatus, nextURL string, now time.Time) {
	if strings.TrimSpace(status.URL) == "" || status.URL == nextURL || len(a.castQueue) >= maxCastQueueItems {
		return
	}
	for _, queued := range a.castQueue {
		if queued.URL == status.URL {
			return
		}
	}
	a.castQueue = append(a.castQueue, CastQueueItem{
		ID:                newCastQueueItemID("loop-"),
		URL:               status.URL,
		Title:             status.Title,
		Source:            status.Source,
		AddedBy:           "列表循环",
		Mode:              status.Mode,
		AudioDeviceID:     status.AudioDeviceID,
		ReceiverDisplayID: status.ReceiverDisplayID,
		AddedAt:           now,
		bilibili:          status.Bilibili,
		sourceRefresh:     a.sourceRefreshForStatusLocked(status),
	})
}

func castReceiverUpdateShouldNotifyAVTransport(before, after CastStatus) bool {
	if before.Active != after.Active || before.ID != after.ID || before.URL != after.URL {
		return true
	}
	if before.Status != after.Status || before.DurationSeconds != after.DurationSeconds {
		return true
	}
	return false
}

func (a *App) stopCast(origin string) CastStatus {
	a.castMu.Lock()
	a.stopCastRecoveryTimerLocked()
	before := a.castSession
	wasActive := a.castSession.Active
	stoppedSessionID := a.castSession.ID
	title := a.castSession.Title
	if a.castSession.Active {
		a.logEvent("投屏停止：%s -> %s", origin, title)
	}
	a.castBackStack = nil
	a.castSession.CommandSeq++
	a.castSession.Command = "stop"
	a.castSession.Active = false
	a.castSession.Status = "stopped"
	a.castSession.PositionSeconds = 0
	a.castSession.DurationSeconds = 0
	a.castSession.PlaybackRate = 0
	a.castSession.AudioDeviceID = ""
	a.castSession.AudioDeviceName = ""
	a.castSession.ReceiverDisplayID = ""
	a.castSession.ReceiverDisplayName = ""
	a.castSession.Recovery = nil
	a.castPrepared = preparedCastStart{}
	a.castSession.UpdatedAt = time.Now()
	a.castSession.ReceiverURL = a.PrimaryRemoteURL() + "/cast"
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()
	a.rememberCastProgress(before, false, true)
	a.cancelEndOfContentPlaybackTimer("cast", stoppedSessionID)
	if a.mpv != nil {
		a.mpv.Stop()
	}
	a.signalFCastState()
	if wasActive {
		a.notifyDLNAEventSubscribers("AVTransport")
	}
	return status
}

func (a *App) currentCastStatus() CastStatus {
	a.castMu.RLock()
	defer a.castMu.RUnlock()
	status := a.castStatusResponseLocked()
	status = withReceiverHealth(status, time.Now())
	return status
}

func withReceiverHealth(status CastStatus, now time.Time) CastStatus {
	if !status.Active || !strings.EqualFold(status.Mode, "media") || strings.EqualFold(status.Status, "ended") || strings.EqualFold(status.Status, "stopped") {
		return status
	}
	if !status.ReceiverUpdatedAt.IsZero() {
		if now.Sub(status.ReceiverUpdatedAt) > castReceiverStaleAfter {
			status.Status = "error"
			status.Error = firstNonEmpty(status.Error, castReceiverLostMessage)
		}
		return status
	}
	if !status.StartedAt.IsZero() && now.Sub(status.StartedAt) > castReceiverStartGrace {
		status.Status = "error"
		status.Error = firstNonEmpty(status.Error, "投屏接收页未连接")
	}
	return status
}

func (a *App) queueCast(req castStartRequest, origin string) (CastQueueResponse, error) {
	prepared, err := prepareCastStart(req, origin)
	if err != nil {
		return CastQueueResponse{}, err
	}
	requestedPosition := strings.ToLower(strings.TrimSpace(req.QueuePosition))
	explicitPosition := requestedPosition != ""
	if requestedPosition == "" {
		requestedPosition = "end"
	}
	if requestedPosition != "next" && requestedPosition != "end" {
		return CastQueueResponse{}, errors.New("待播位置无效")
	}
	now := time.Now()
	item := CastQueueItem{
		ID:                newCastQueueItemID("queue-"),
		URL:               prepared.URL,
		Title:             prepared.Title,
		Source:            prepared.Source,
		AddedBy:           normalizedCastActorLabel(origin),
		Mode:              prepared.Mode,
		AudioDeviceID:     prepared.AudioDeviceID,
		ReceiverDisplayID: prepared.ReceiverDisplayID,
		StartTime:         prepared.StartTime,
		AddedAt:           now,
		bilibili:          prepared.bilibili,
		sourceRefresh:     cloneCastSourceRefresh(prepared.SourceRefresh),
	}

	a.castMu.Lock()
	beforeQueue := cloneCastQueue(a.castQueue)
	for index, queued := range a.castQueue {
		if queued.URL == prepared.URL {
			if !explicitPosition {
				a.castMu.Unlock()
				return CastQueueResponse{}, errors.New("待播队列已有这个链接")
			}
			item.ID = queued.ID
			item.AddedAt = queued.AddedAt
			item.AddedBy = firstNonEmpty(strings.TrimSpace(queued.AddedBy), item.AddedBy)
			a.castQueue = append(a.castQueue[:index], a.castQueue[index+1:]...)
			if requestedPosition == "next" {
				a.castQueue = append([]CastQueueItem{item}, a.castQueue...)
			} else {
				a.castQueue = append(a.castQueue, item)
			}
			a.recordCastQueueChangeLocked(beforeQueue, origin, castQueuePositionAction(requestedPosition), prepared.Title, true)
			queue := a.castQueueResponseLocked()
			a.castMu.Unlock()
			a.logEvent("投屏队列位置已更新：%s -> %s", origin, prepared.Title)
			return queue, nil
		}
	}
	if len(a.castQueue) >= maxCastQueueItems {
		a.castMu.Unlock()
		return CastQueueResponse{}, fmt.Errorf("待播队列最多 %d 条", maxCastQueueItems)
	}
	if requestedPosition == "next" {
		a.castQueue = append([]CastQueueItem{item}, a.castQueue...)
	} else {
		a.castQueue = append(a.castQueue, item)
	}
	a.recordCastQueueChangeLocked(beforeQueue, origin, castQueuePositionAction(requestedPosition), prepared.Title, true)
	queue := a.castQueueResponseLocked()
	a.castMu.Unlock()
	if requestedPosition == "next" {
		a.logEvent("投屏设为下一条：%s -> %s", origin, prepared.Title)
	} else {
		a.logEvent("投屏加入队列：%s -> %s", origin, prepared.Title)
	}
	a.rememberCastHistory(CastStatus{
		URL:               prepared.URL,
		Title:             prepared.Title,
		Source:            prepared.Source,
		Mode:              prepared.Mode,
		AudioDeviceID:     prepared.AudioDeviceID,
		ReceiverDisplayID: prepared.ReceiverDisplayID,
	}, origin)
	return queue, nil
}

func castQueuePositionAction(position string) string {
	if position == "next" {
		return "设为下一条"
	}
	return "加入队尾"
}

func newCastQueueItemID(prefix string) string {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err == nil {
		return prefix + hex.EncodeToString(buffer)
	}
	return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
}

func (a *App) removeQueuedCast(id string, origin string) (CastQueueResponse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return CastQueueResponse{}, errors.New("队列项不能为空")
	}
	a.castMu.Lock()
	defer a.castMu.Unlock()
	index := a.findQueuedCastLocked(id)
	if index < 0 {
		return CastQueueResponse{}, errors.New("队列项不存在")
	}
	beforeQueue := cloneCastQueue(a.castQueue)
	item := a.popQueuedCastLocked(index)
	a.recordCastQueueChangeLocked(beforeQueue, origin, "移出队列", firstNonEmpty(item.Title, item.URL), true)
	a.logEvent("投屏移出队列：%s -> %s", origin, item.Title)
	return a.castQueueResponseLocked(), nil
}

func (a *App) clearCastQueue(origin string) CastQueueResponse {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	count := len(a.castQueue)
	beforeQueue := cloneCastQueue(a.castQueue)
	a.castQueue = nil
	if count > 0 {
		a.recordCastQueueChangeLocked(beforeQueue, origin, "清空队列", fmt.Sprintf("%d 条内容", count), true)
		a.logEvent("投屏清空队列：%s -> %d 条", origin, count)
	}
	return a.castQueueResponseLocked()
}

func (a *App) reorderCastQueue(ids []string, origin string) (CastQueueResponse, error) {
	cleaned := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			return CastQueueResponse{}, errors.New("队列项不能为空")
		}
		if _, ok := seen[id]; ok {
			return CastQueueResponse{}, errors.New("队列顺序包含重复项目")
		}
		seen[id] = struct{}{}
		cleaned = append(cleaned, id)
	}

	a.castMu.Lock()
	defer a.castMu.Unlock()
	beforeQueue := cloneCastQueue(a.castQueue)
	if len(cleaned) != len(a.castQueue) {
		return CastQueueResponse{}, errors.New("队列顺序不完整")
	}
	byID := make(map[string]CastQueueItem, len(a.castQueue))
	for _, item := range a.castQueue {
		byID[item.ID] = item
	}
	ordered := make([]CastQueueItem, len(cleaned))
	changed := false
	for index, id := range cleaned {
		item, ok := byID[id]
		if !ok {
			return CastQueueResponse{}, errors.New("队列项不存在")
		}
		ordered[index] = item
		if a.castQueue[index].ID != id {
			changed = true
		}
	}
	a.castQueue = ordered
	if changed {
		a.recordCastQueueChangeLocked(beforeQueue, origin, "调整顺序", fmt.Sprintf("%d 条内容", len(ordered)), true)
		a.logEvent("投屏队列顺序已更新：%s", origin)
	}
	return a.castQueueResponseLocked(), nil
}

func (a *App) moveQueuedCast(id string, action string, requestedIndex *int, origin string) (CastQueueResponse, error) {
	id = strings.TrimSpace(id)
	action = strings.ToLower(strings.TrimSpace(action))
	if id == "" {
		return CastQueueResponse{}, errors.New("队列项不能为空")
	}
	if action != "first" && action != "up" && action != "down" && action != "position" {
		return CastQueueResponse{}, errors.New("队列移动动作无效")
	}
	if action == "position" && requestedIndex == nil {
		return CastQueueResponse{}, errors.New("目标位置不能为空")
	}

	a.castMu.Lock()
	defer a.castMu.Unlock()
	index := a.findQueuedCastLocked(id)
	if index < 0 {
		return CastQueueResponse{}, errors.New("队列项不存在")
	}
	target := index
	switch action {
	case "first":
		target = 0
	case "up":
		if target > 0 {
			target--
		}
	case "down":
		if target+1 < len(a.castQueue) {
			target++
		}
	case "position":
		if *requestedIndex < 0 || *requestedIndex >= len(a.castQueue) {
			return CastQueueResponse{}, errors.New("目标位置已变化，请刷新后重试")
		}
		target = *requestedIndex
	}
	if target == index {
		return a.castQueueResponseLocked(), nil
	}

	beforeQueue := cloneCastQueue(a.castQueue)
	item := a.castQueue[index]
	a.castQueue = append(a.castQueue[:index], a.castQueue[index+1:]...)
	a.castQueue = append(a.castQueue, CastQueueItem{})
	copy(a.castQueue[target+1:], a.castQueue[target:])
	a.castQueue[target] = item
	changeAction := map[string]string{"first": "设为下一条", "up": "上移一位", "down": "下移一位"}[action]
	if action == "position" {
		changeAction = fmt.Sprintf("移到第 %d 条", target+1)
	}
	a.recordCastQueueChangeLocked(beforeQueue, origin, changeAction, firstNonEmpty(item.Title, item.URL), true)
	a.logEvent("投屏队列项目已移动：%s -> %s", origin, firstNonEmpty(item.Title, item.URL))
	return a.castQueueResponseLocked(), nil
}

func (a *App) batchQueuedCasts(ids []string, action string, origin string) (CastQueueResponse, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action != "next" && action != "end" && action != "remove" {
		return CastQueueResponse{}, errors.New("批量队列动作无效")
	}
	selectedIDs := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			return CastQueueResponse{}, errors.New("队列项不能为空")
		}
		if _, exists := selectedIDs[id]; exists {
			return CastQueueResponse{}, errors.New("批量选择包含重复项目")
		}
		selectedIDs[id] = struct{}{}
	}
	if len(selectedIDs) == 0 {
		return CastQueueResponse{}, errors.New("请至少选择一条待播内容")
	}

	a.castMu.Lock()
	defer a.castMu.Unlock()
	selected := make([]CastQueueItem, 0, len(selectedIDs))
	remaining := make([]CastQueueItem, 0, len(a.castQueue))
	for _, item := range a.castQueue {
		if _, ok := selectedIDs[item.ID]; ok {
			selected = append(selected, item)
		} else {
			remaining = append(remaining, item)
		}
	}
	if len(selected) != len(selectedIDs) {
		return CastQueueResponse{}, errors.New("待播队列已变化，请刷新后重试")
	}

	beforeQueue := cloneCastQueue(a.castQueue)
	ordered := remaining
	switch action {
	case "next":
		ordered = append(append(make([]CastQueueItem, 0, len(a.castQueue)), selected...), remaining...)
	case "end":
		ordered = append(append(make([]CastQueueItem, 0, len(a.castQueue)), remaining...), selected...)
	}
	changed := len(ordered) != len(a.castQueue)
	if !changed {
		for index := range ordered {
			if ordered[index].ID != a.castQueue[index].ID {
				changed = true
				break
			}
		}
	}
	if !changed {
		return a.castQueueResponseLocked(), nil
	}

	a.castQueue = ordered
	actionLabel := map[string]string{
		"next":   fmt.Sprintf("%d 条设为接下来", len(selected)),
		"end":    fmt.Sprintf("%d 条移到队尾", len(selected)),
		"remove": fmt.Sprintf("移出 %d 条", len(selected)),
	}[action]
	a.recordCastQueueChangeLocked(beforeQueue, origin, actionLabel, "", true)
	a.logEvent("投屏队列批量操作：%s -> %s", origin, actionLabel)
	return a.castQueueResponseLocked(), nil
}

func (a *App) shuffleCastQueue(origin string) (CastQueueResponse, error) {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if len(a.castQueue) < 2 {
		return CastQueueResponse{}, errors.New("至少需要两条待播内容才能打乱")
	}
	beforeQueue := cloneCastQueue(a.castQueue)
	shuffled := cloneCastQueue(a.castQueue)
	for index := len(shuffled) - 1; index > 0; index-- {
		target := randv2.IntN(index + 1)
		shuffled[index], shuffled[target] = shuffled[target], shuffled[index]
	}
	if castQueueOrderEqual(beforeQueue, shuffled) {
		first := shuffled[0]
		copy(shuffled, shuffled[1:])
		shuffled[len(shuffled)-1] = first
	}
	a.castQueue = shuffled
	a.recordCastQueueChangeLocked(beforeQueue, origin, "打乱待播", fmt.Sprintf("%d 条内容", len(shuffled)), true)
	a.logEvent("投屏待播队列已打乱：%s -> %d 条", origin, len(shuffled))
	return a.castQueueResponseLocked(), nil
}

func castQueueOrderEqual(left, right []CastQueueItem) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].ID != right[index].ID {
			return false
		}
	}
	return true
}

func (a *App) updateQueuedCastDisplay(id string, target string, origin string) (CastQueueResponse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return CastQueueResponse{}, errors.New("队列项不能为空")
	}
	receiverDisplayID := sanitizeCastTargetID(target)
	if strings.TrimSpace(target) != "" && receiverDisplayID == "" {
		return CastQueueResponse{}, errors.New("投屏显示器无效")
	}

	a.castMu.Lock()
	defer a.castMu.Unlock()
	index := a.findQueuedCastLocked(id)
	if index < 0 {
		return CastQueueResponse{}, errors.New("队列项不存在")
	}
	if a.castQueue[index].ReceiverDisplayID != receiverDisplayID {
		beforeQueue := cloneCastQueue(a.castQueue)
		a.castQueue[index].ReceiverDisplayID = receiverDisplayID
		a.recordCastQueueChangeLocked(beforeQueue, origin, "更换目标屏", firstNonEmpty(a.castQueue[index].Title, a.castQueue[index].URL), true)
		a.logEvent("待播目标屏已更新：%s -> %s", origin, firstNonEmpty(receiverDisplayID, "自动"))
	}
	return a.castQueueResponseLocked(), nil
}

func (a *App) playQueuedCast(ctx context.Context, id string, origin string) (CastQueuePlayResponse, error) {
	id = strings.TrimSpace(id)
	a.castMu.Lock()
	if len(a.castQueue) == 0 {
		a.castMu.Unlock()
		return CastQueuePlayResponse{}, errors.New("待播队列为空")
	}
	index := 0
	if id != "" {
		index = a.findQueuedCastLocked(id)
		if index < 0 {
			a.castMu.Unlock()
			return CastQueuePlayResponse{}, errors.New("队列项不存在")
		}
	}
	before := a.castSession
	now := time.Now()
	beforeQueue := cloneCastQueue(a.castQueue)
	item := a.popQueuedCastLocked(index)
	if normalizeCastQueuePlaybackMode(a.castQueuePlaybackMode) == castQueuePlaybackRepeatAll && before.Active {
		a.appendFinishedCastForLoopLocked(before, item.URL, now)
	}
	a.recordCastQueueChangeLocked(beforeQueue, origin, "开始播放", firstNonEmpty(item.Title, item.URL), false)
	prepared := preparedCastFromQueueItem(item)
	status := a.startCastPreparedLocked(prepared, now, true)
	queue := a.castQueueResponseLocked()
	a.castMu.Unlock()
	a.rememberCastProgress(before, false, true)
	a.logEvent("投屏播放队列：%s -> %s", origin, status.Title)
	a.launchCastTargetIfNeeded(ctx, before, now, status, prepared)
	status = a.currentCastStatus()
	status = a.handoffStartedCastToDisplay(ctx, item.ReceiverDisplayID, status)
	a.rememberCastHistory(status, origin)
	a.notifyDLNAEventSubscribers("AVTransport")
	return CastQueuePlayResponse{
		Cast:  status,
		Queue: queue,
	}, nil
}

func (a *App) rememberCastHistory(status CastStatus, origin string) {
	if strings.TrimSpace(status.URL) == "" {
		return
	}
	if _, err := a.store.RememberCastHistory(store.CastHistoryItem{
		URL:               status.URL,
		Title:             status.Title,
		Source:            firstNonEmpty(status.Source, origin),
		Mode:              status.Mode,
		AudioDeviceID:     status.AudioDeviceID,
		ReceiverDisplayID: status.ReceiverDisplayID,
	}); err != nil {
		a.logger.Printf("remember cast history failed: %v", err)
	}
	if _, err := a.store.MarkCastFavoriteUsed(status.URL); err != nil {
		a.logger.Printf("mark cast favorite used failed: %v", err)
	}
}

func (a *App) rememberCastProgress(status CastStatus, completed, force bool) {
	if strings.TrimSpace(status.URL) == "" || status.DurationSeconds <= 0 {
		return
	}
	if _, err := a.store.UpdateCastPlaybackProgress(status.URL, status.PositionSeconds, status.DurationSeconds, completed, force); err != nil {
		a.logger.Printf("remember cast progress failed: %v", err)
	}
}

func (a *App) currentCastQueue() CastQueueResponse {
	a.castMu.RLock()
	defer a.castMu.RUnlock()
	return a.castQueueResponseLocked()
}

func (a *App) castQueueResponseLocked() CastQueueResponse {
	lastChange := cloneCastQueueChange(a.castQueueLastChange)
	if lastChange != nil {
		lastChange.UndoAvailable = a.castQueueUndo != nil && a.castQueueUndo.Revision == a.castQueueRevision
	}
	return CastQueueResponse{
		Items:                 cloneCastQueue(a.castQueue),
		Max:                   maxCastQueueItems,
		Revision:              a.castQueueRevision,
		Persisted:             a.castQueuePersisted,
		LastChange:            lastChange,
		PlaybackMode:          normalizeCastQueuePlaybackMode(a.castQueuePlaybackMode),
		PlaybackModeLabel:     castQueuePlaybackModeLabel(a.castQueuePlaybackMode),
		PlaybackModeActor:     a.castPlaybackModeActor,
		PlaybackModeChangedAt: a.castPlaybackModeChangedAt,
	}
}

func (a *App) setCastQueuePlaybackMode(mode string, origin string) (CastQueueResponse, error) {
	mode, ok := validateCastQueuePlaybackMode(mode)
	if !ok {
		return CastQueueResponse{}, errors.New("投屏播放方式无效")
	}
	a.castPlaybackModeMu.Lock()
	defer a.castPlaybackModeMu.Unlock()
	if err := a.store.SetCastQueuePlaybackMode(mode); err != nil {
		return CastQueueResponse{}, err
	}
	a.castMu.Lock()
	a.castQueuePlaybackMode = mode
	a.castPlaybackModeActor = normalizedCastActorLabel(origin)
	a.castPlaybackModeChangedAt = time.Now()
	response := a.castQueueResponseLocked()
	a.castMu.Unlock()
	a.logEvent("投屏播放方式：%s -> %s", origin, castQueuePlaybackModeLabel(mode))
	return response, nil
}

func (a *App) reloadCastQueuePlaybackMode(origin string) {
	a.castPlaybackModeMu.Lock()
	defer a.castPlaybackModeMu.Unlock()
	a.castMu.Lock()
	a.castQueuePlaybackMode = a.store.CastQueuePlaybackMode()
	a.castPlaybackModeActor = normalizedCastActorLabel(origin)
	a.castPlaybackModeChangedAt = time.Now()
	a.castMu.Unlock()
}

func normalizeCastQueuePlaybackMode(mode string) string {
	if normalized, ok := validateCastQueuePlaybackMode(mode); ok {
		return normalized
	}
	return castQueuePlaybackSequence
}

func validateCastQueuePlaybackMode(mode string) (string, bool) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	switch mode {
	case castQueuePlaybackSequence, castQueuePlaybackRepeatOne, castQueuePlaybackRepeatAll:
		return mode, true
	default:
		return "", false
	}
}

func castQueuePlaybackModeLabel(mode string) string {
	switch normalizeCastQueuePlaybackMode(mode) {
	case castQueuePlaybackRepeatOne:
		return "单集循环"
	case castQueuePlaybackRepeatAll:
		return "列表循环"
	default:
		return "顺序播放"
	}
}

func (a *App) recordCastQueueChangeLocked(before []CastQueueItem, origin string, action string, itemTitle string, undoable bool) {
	a.castQueueRevision++
	a.castQueueLastChange = &CastQueueChange{
		Revision:  a.castQueueRevision,
		Actor:     normalizedCastActorLabel(origin),
		Action:    strings.TrimSpace(action),
		ItemTitle: strings.TrimSpace(itemTitle),
		ChangedAt: time.Now(),
	}
	if undoable {
		a.castQueueUndo = &castQueueUndoState{Revision: a.castQueueRevision, Items: cloneCastQueue(before)}
	} else {
		a.castQueueUndo = nil
	}
	a.persistCastQueueLocked()
}

func (a *App) undoCastQueue(revision uint64, origin string) (CastQueueResponse, error) {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if revision == 0 || a.castQueueUndo == nil || a.castQueueUndo.Revision != revision || a.castQueueRevision != revision {
		return CastQueueResponse{}, errors.New("队列已被其他操作更新，请刷新后重试")
	}
	undone := cloneCastQueueChange(a.castQueueLastChange)
	undoneAction := "上一步"
	undoneTitle := ""
	if undone != nil {
		undoneAction = firstNonEmpty(undone.Action, undoneAction)
		undoneTitle = undone.ItemTitle
	}
	a.castQueue = cloneCastQueue(a.castQueueUndo.Items)
	a.castQueueUndo = nil
	a.castQueueRevision++
	a.castQueueLastChange = &CastQueueChange{
		Revision:  a.castQueueRevision,
		Actor:     normalizedCastActorLabel(origin),
		Action:    "撤销上一步",
		ItemTitle: firstNonEmpty(undoneTitle, undoneAction),
		ChangedAt: time.Now(),
	}
	a.persistCastQueueLocked()
	a.logEvent("投屏队列操作已撤销：%s -> %s", origin, undoneAction)
	return a.castQueueResponseLocked(), nil
}

func normalizedCastActorLabel(origin string) string {
	return firstNonEmpty(strings.TrimSpace(origin), "电脑")
}

func cloneCastQueueChange(change *CastQueueChange) *CastQueueChange {
	if change == nil {
		return nil
	}
	cloned := *change
	return &cloned
}

func (a *App) findQueuedCastLocked(id string) int {
	for index, item := range a.castQueue {
		if item.ID == id {
			return index
		}
	}
	return -1
}

func (a *App) popQueuedCastLocked(index int) CastQueueItem {
	item := a.castQueue[index]
	a.castQueue = append(a.castQueue[:index], a.castQueue[index+1:]...)
	return item
}

func cloneCastQueue(items []CastQueueItem) []CastQueueItem {
	if len(items) == 0 {
		return nil
	}
	cloned := make([]CastQueueItem, len(items))
	copy(cloned, items)
	return cloned
}

func (a *App) restorePersistedCastQueue(items []store.CastQueueItem) {
	now := time.Now()
	restored := make([]CastQueueItem, 0, min(len(items), maxCastQueueItems))
	seenIDs := make(map[string]bool, len(items))
	seenURLs := make(map[string]bool, len(items))
	dropped := 0
	for _, saved := range items {
		normalizedURL, parsed, err := normalizeCastURL(saved.URL)
		if err != nil || seenIDs[saved.ID] || seenURLs[normalizedURL] {
			dropped++
			continue
		}
		if parsed.Path == "/api/files/media" {
			fileID := strings.TrimSpace(parsed.Query().Get("id"))
			if fileID == "" {
				dropped++
				continue
			}
			if _, _, err := a.sharedFileByID(fileID); err != nil {
				dropped++
				continue
			}
		}
		id := strings.TrimSpace(saved.ID)
		if id == "" {
			id = newCastQueueItemID("restored-")
		}
		mode := strings.TrimSpace(saved.Mode)
		if mode == "" {
			mode = inferCastMode(parsed)
		}
		addedAt := saved.AddedAt
		if addedAt.IsZero() {
			addedAt = now
		}
		restored = append(restored, CastQueueItem{
			ID:                id,
			URL:               normalizedURL,
			Title:             firstNonEmpty(strings.TrimSpace(saved.Title), castTitleFromURL(parsed)),
			Source:            firstNonEmpty(strings.TrimSpace(saved.Source), "已恢复待播"),
			AddedBy:           firstNonEmpty(strings.TrimSpace(saved.AddedBy), "电脑"),
			Mode:              mode,
			AudioDeviceID:     sanitizeAudioDeviceID(saved.AudioDeviceID),
			ReceiverDisplayID: sanitizeCastTargetID(saved.ReceiverDisplayID),
			StartTime:         clampSeconds(saved.StartTime),
			AddedAt:           addedAt,
		})
		seenIDs[id] = true
		seenURLs[normalizedURL] = true
		if len(restored) == maxCastQueueItems {
			break
		}
	}

	a.castMu.Lock()
	a.castQueue = restored
	a.castQueuePersisted = true
	if len(restored) > 0 {
		a.castQueueRevision = 1
		a.castQueueLastChange = &CastQueueChange{
			Revision:  1,
			Actor:     "电脑",
			Action:    "恢复待播",
			ItemTitle: fmt.Sprintf("%d 条内容", len(restored)),
			ChangedAt: now,
		}
	}
	if dropped > 0 {
		a.persistCastQueueLocked()
	}
	a.castMu.Unlock()
	if len(restored) > 0 {
		a.logEvent("已恢复待播队列：电脑 -> %d 条", len(restored))
	}
	if dropped > 0 {
		a.logger.Printf("恢复待播时清理失效内容：%d 条", dropped)
	}
}

func (a *App) persistCastQueueLocked() {
	items := make([]store.CastQueueItem, len(a.castQueue))
	for index, item := range a.castQueue {
		items[index] = store.CastQueueItem{
			ID:                item.ID,
			URL:               item.URL,
			Title:             item.Title,
			Source:            item.Source,
			AddedBy:           item.AddedBy,
			Mode:              item.Mode,
			AudioDeviceID:     item.AudioDeviceID,
			ReceiverDisplayID: item.ReceiverDisplayID,
			StartTime:         item.StartTime,
			AddedAt:           item.AddedAt,
		}
	}
	if err := a.store.SetCastQueue(items); err != nil {
		a.castQueuePersisted = false
		a.logger.Printf("保存待播队列失败：%v", err)
		return
	}
	a.castQueuePersisted = true
}

func (a *App) describeCastDisplayTarget(ctx context.Context, target string) (string, string) {
	displays, displayError := a.displaySnapshot(ctx)
	if displayError == "" {
		for _, display := range displays {
			if castDisplayMatches(display, target) {
				id := display.ID
				if id == "" && display.Index > 0 {
					id = fmt.Sprintf("display-%d", display.Index)
				}
				return id, castDisplayLabel(display)
			}
		}
	}
	return target, strings.ToUpper(target)
}

func castDisplayMatches(display control.DisplayInfo, target string) bool {
	normalized := strings.ToLower(strings.TrimSpace(target))
	if normalized == "" {
		return false
	}
	candidates := []string{
		display.ID,
		display.DeviceName,
		display.MonitorID,
	}
	if display.Index > 0 {
		index := strconv.Itoa(display.Index)
		candidates = append(candidates, index, "e"+index, "display-"+index)
	}
	for _, candidate := range candidates {
		if strings.ToLower(strings.TrimSpace(candidate)) == normalized {
			return true
		}
	}
	return false
}

func castDisplayLabel(display control.DisplayInfo) string {
	if display.Index > 0 {
		name := strings.TrimSpace(display.Alias)
		if name == "" {
			name = strings.TrimSpace(display.Name)
		}
		if name == "" {
			name = strings.TrimSpace(display.Adapter)
		}
		if name != "" {
			return fmt.Sprintf("E%d %s", display.Index, name)
		}
		return fmt.Sprintf("E%d", display.Index)
	}
	if display.Alias != "" {
		return display.Alias
	}
	if display.Name != "" {
		return display.Name
	}
	if display.DeviceName != "" {
		return display.DeviceName
	}
	if display.ID != "" {
		return display.ID
	}
	return "显示器"
}

func sanitizeCastTargetID(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return ""
	}
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' || char == '_' || char == '.' {
			continue
		}
		return ""
	}
	return value
}

func (a *App) performCastFallbackControl(ctx context.Context, action string) error {
	switch action {
	case "play_pause", "pause", "resume":
		return a.executor.MediaCommand(ctx, "play_pause")
	case "seek_back":
		return a.runShortcut(ctx, "video_seek_back")
	case "seek_forward":
		return a.runShortcut(ctx, "video_seek_forward")
	case "prev_episode":
		return a.runShortcut(ctx, "video_prev_episode")
	case "next_episode":
		return a.runShortcut(ctx, "video_next_episode")
	case "seek", "quality_menu", "speed_down", "speed_reset", "speed_up":
		return nil
	case "volume_up":
		return a.executor.MediaCommand(ctx, "volume_up")
	case "volume_down":
		return a.executor.MediaCommand(ctx, "volume_down")
	case "mute":
		return a.executor.MediaCommand(ctx, "mute")
	case "fullscreen":
		return a.runShortcut(ctx, "browser_fullscreen")
	default:
		return nil
	}
}

func normalizeCastURL(raw string) (string, *url.URL, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil, errors.New("投屏链接不能为空")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", nil, errors.New("请输入完整的 http 或 https 链接")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", nil, errors.New("当前仅支持 http / https 内容投屏")
	}
	return parsed.String(), parsed, nil
}

func prepareCastStart(req castStartRequest, fallbackSource string) (preparedCastStart, error) {
	normalizedURL, parsed, err := normalizeCastURL(req.URL)
	if err != nil {
		return preparedCastStart{}, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = castTitleFromURL(parsed)
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = strings.TrimSpace(fallbackSource)
	}
	if source == "" {
		source = "CAATV Cast"
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = inferCastMode(parsed)
	}
	receiverDisplayID := sanitizeCastTargetID(req.ReceiverDisplayID)
	if strings.TrimSpace(req.ReceiverDisplayID) != "" && receiverDisplayID == "" {
		return preparedCastStart{}, errors.New("投屏显示器无效")
	}
	audioDeviceID := sanitizeAudioDeviceID(req.AudioDeviceID)
	if strings.TrimSpace(req.AudioDeviceID) != "" && audioDeviceID == "" {
		return preparedCastStart{}, errors.New("播放扬声器无效")
	}
	if audioDeviceID != "" && !strings.EqualFold(mode, "media") {
		return preparedCastStart{}, errors.New("指定扬声器仅支持直链媒体和本地文件；网页内容请在“应用声音”中为浏览器选择扬声器")
	}
	return preparedCastStart{
		bilibili:          req.bilibili,
		URL:               normalizedURL,
		Title:             title,
		Source:            source,
		Mode:              mode,
		AudioDeviceID:     audioDeviceID,
		ReceiverDisplayID: receiverDisplayID,
		Container:         strings.TrimSpace(req.Container),
		Headers:           req.Headers,
		StartTime:         clampSeconds(valueOrZero(req.StartTime)),
		Volume:            req.Volume,
		Speed:             req.Speed,
		SourceRefresh:     cloneCastSourceRefresh(req.SourceRefresh),
	}, nil
}

func cloneCastSourceRefresh(source *castSourceRefreshSpec) *castSourceRefreshSpec {
	if source == nil {
		return nil
	}
	cloned := &castSourceRefreshSpec{
		Kind:         source.Kind,
		Label:        source.Label,
		QualityCode:  source.QualityCode,
		QualityLabel: source.QualityLabel,
	}
	if len(source.Params) > 0 {
		cloned.Params = make(map[string]string, len(source.Params))
		for key, value := range source.Params {
			cloned.Params[key] = value
		}
	}
	if len(source.QualityOptions) > 0 {
		cloned.QualityOptions = append([]CastQualityOption(nil), source.QualityOptions...)
	}
	return cloned
}

func clonePreparedCastStart(prepared preparedCastStart) preparedCastStart {
	cloned := prepared
	if len(prepared.Headers) > 0 {
		cloned.Headers = make(map[string]string, len(prepared.Headers))
		for key, value := range prepared.Headers {
			cloned.Headers[key] = value
		}
	}
	cloned.SourceRefresh = cloneCastSourceRefresh(prepared.SourceRefresh)
	return cloned
}

func (a *App) sourceRefreshForStatusLocked(status CastStatus) *castSourceRefreshSpec {
	if a.castPrepared.URL != status.URL {
		return nil
	}
	return cloneCastSourceRefresh(a.castPrepared.SourceRefresh)
}

func sanitizeAudioDeviceID(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if len(value) > 512 || strings.ContainsAny(value, "\r\n\x00") {
		return ""
	}
	return value
}

func (a *App) describeAudioDevice(deviceID string) string {
	deviceID = sanitizeAudioDeviceID(deviceID)
	if deviceID == "" {
		return "系统默认"
	}
	a.audioRoutingMu.Lock()
	defer a.audioRoutingMu.Unlock()
	for _, device := range a.audioRouting.Devices {
		if device.ID == deviceID {
			return firstNonEmpty(strings.TrimSpace(device.Name), "指定扬声器")
		}
	}
	return "指定扬声器"
}

func castTitleFromURL(parsed *url.URL) string {
	leaf := path.Base(parsed.Path)
	if leaf != "." && leaf != "/" && leaf != "" {
		return leaf
	}
	return parsed.Host
}

func inferCastMode(parsed *url.URL) string {
	ext := strings.ToLower(path.Ext(parsed.Path))
	switch ext {
	case ".mp4", ".webm", ".ogg", ".ogv", ".mov", ".m4v", ".m3u8", ".mpd", ".mp3", ".m4a", ".aac", ".wav", ".flac":
		return "media"
	default:
		return "page"
	}
}

func castStatusForAction(action, fallback string) string {
	switch action {
	case "pause":
		return "paused"
	case "resume", "play_pause", "seek", "seek_back", "seek_forward", "prev_episode", "next_episode", "speed_down", "speed_reset", "speed_up", "set_speed", "set_volume":
		return "playing"
	case "stop":
		return "stopped"
	default:
		if fallback == "" {
			return "playing"
		}
		return fallback
	}
}

func valueOrZero(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

func sanitizeCastStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "loading", "loaded", "playing", "paused", "ended", "stopped", "error":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return ""
	}
}

func clampSeconds(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 86400 {
		return 86400
	}
	return value
}

func clampCastPlaybackRate(value float64) float64 {
	if value < 0.25 || value > 4 {
		return 0
	}
	return value
}
