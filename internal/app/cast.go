package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	Active                bool      `json:"active"`
	ID                    string    `json:"id,omitempty"`
	URL                   string    `json:"url,omitempty"`
	Title                 string    `json:"title,omitempty"`
	Source                string    `json:"source,omitempty"`
	Mode                  string    `json:"mode,omitempty"`
	Status                string    `json:"status,omitempty"`
	Error                 string    `json:"error,omitempty"`
	PresentationStatus    string    `json:"presentationStatus,omitempty"`
	PresentationError     string    `json:"presentationError,omitempty"`
	PresentationUpdatedAt time.Time `json:"presentationUpdatedAt,omitempty"`
	PresentationSeq       int       `json:"presentationSeq,omitempty"`
	CleanupPending        bool      `json:"cleanupPending,omitempty"`
	PositionSeconds       float64   `json:"positionSeconds,omitempty"`
	DurationSeconds       float64   `json:"durationSeconds,omitempty"`
	PlaybackRate          float64   `json:"playbackRate,omitempty"`
	ReceiverKind          string    `json:"receiverKind,omitempty"`
	ReceiverDisplayID     string    `json:"receiverDisplayId,omitempty"`
	ReceiverDisplayName   string    `json:"receiverDisplayName,omitempty"`
	ReceiverDisplayX      int       `json:"receiverDisplayX,omitempty"`
	ReceiverDisplayY      int       `json:"receiverDisplayY,omitempty"`
	ReceiverDisplayWidth  int       `json:"receiverDisplayWidth,omitempty"`
	ReceiverDisplayHeight int       `json:"receiverDisplayHeight,omitempty"`
	ReceiverUpdatedAt     time.Time `json:"receiverUpdatedAt,omitempty"`
	CanPrevious           bool      `json:"canPrevious,omitempty"`
	StartedAt             time.Time `json:"startedAt,omitempty"`
	UpdatedAt             time.Time `json:"updatedAt,omitempty"`
	ReceiverURL           string    `json:"receiverURL,omitempty"`
	Command               string    `json:"command,omitempty"`
	CommandValue          float64   `json:"commandValue,omitempty"`
	CommandSeq            int       `json:"commandSeq,omitempty"`
}

const (
	maxCastQueueItems       = 24
	maxCastBackStackItems   = 24
	castReceiverStaleAfter  = 12 * time.Second
	castReceiverStartGrace  = 18 * time.Second
	castReceiverLostMessage = "投屏接收页心跳超时"

	// Receiver auto-recovery watchdog: how often it checks, how long a once-live
	// receiver may go silent before it is presumed dead, and the minimum gap
	// between relaunch attempts so a slow-to-start browser is not double-opened.
	castReceiverWatchInterval   = 5 * time.Second
	castReceiverRecoverAfter    = 20 * time.Second
	castReceiverRecoverCooldown = 30 * time.Second
)

type CastQueueItem struct {
	ID                string    `json:"id"`
	URL               string    `json:"url"`
	Title             string    `json:"title,omitempty"`
	Source            string    `json:"source,omitempty"`
	Mode              string    `json:"mode,omitempty"`
	ReceiverDisplayID string    `json:"receiverDisplayId,omitempty"`
	AddedAt           time.Time `json:"addedAt"`
}

type CastQueueResponse struct {
	Items []CastQueueItem `json:"items"`
	Max   int             `json:"max"`
}

type CastQueuePlayResponse struct {
	Cast  CastStatus        `json:"cast"`
	Queue CastQueueResponse `json:"queue"`
}

type castStartRequest struct {
	URL               string `json:"url"`
	Title             string `json:"title"`
	Source            string `json:"source"`
	Mode              string `json:"mode"`
	ReceiverDisplayID string `json:"receiverDisplayId"`
}

type castQueueItemRequest struct {
	ID string `json:"id"`
}

type castQueueReorderRequest struct {
	IDs []string `json:"ids"`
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
}

type castReceiverUpdateRequest struct {
	ID                    string   `json:"id,omitempty"`
	ReceiverKind          string   `json:"receiverKind,omitempty"`
	Status                string   `json:"status,omitempty"`
	Error                 string   `json:"error,omitempty"`
	PresentationError     bool     `json:"presentationError,omitempty"`
	PresentationSuccess   bool     `json:"presentationSuccess,omitempty"`
	PresentationRetryable bool     `json:"presentationRetryable,omitempty"`
	NativeRestoreComplete bool     `json:"nativeRestoreComplete,omitempty"`
	PresentationSeq       int      `json:"presentationSeq,omitempty"`
	ReceiverDisplayID     string   `json:"receiverDisplayId,omitempty"`
	ReceiverDisplayX      int      `json:"receiverDisplayX,omitempty"`
	ReceiverDisplayY      int      `json:"receiverDisplayY,omitempty"`
	ReceiverDisplayWidth  int      `json:"receiverDisplayWidth,omitempty"`
	ReceiverDisplayHeight int      `json:"receiverDisplayHeight,omitempty"`
	PositionSeconds       *float64 `json:"positionSeconds,omitempty"`
	DurationSeconds       *float64 `json:"durationSeconds,omitempty"`
	PlaybackRate          *float64 `json:"playbackRate,omitempty"`
}

type castActor struct {
	Label string
	Token string
	Local bool
}

type preparedCastStart struct {
	URL               string
	Title             string
	Source            string
	Mode              string
	ReceiverDisplayID string
}

func (a *App) handleCastStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.allowCastRead(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
		return
	}
	writeJSON(w, http.StatusOK, a.currentCastStatus())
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
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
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
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if mediaType := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0])); mediaType != "application/json" {
		http.Error(w, "content type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	var req castReceiverUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	a.castOpMu.Lock()
	before := a.currentCastStatus()
	if before.Active && strings.TrimSpace(req.ID) != before.ID {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "投屏接收会话已变化"})
		return
	}
	presentationUpdate := req.PresentationError || req.PresentationSuccess || req.PresentationRetryable
	presentationResultCount := 0
	for _, set := range []bool{req.PresentationError, req.PresentationSuccess, req.PresentationRetryable} {
		if set {
			presentationResultCount++
		}
	}
	if presentationResultCount > 1 {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "呈现结果只能设置一种状态"})
		return
	}
	if (req.PresentationError || req.PresentationRetryable) && strings.TrimSpace(req.Error) == "" {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "呈现失败原因不能为空"})
		return
	}
	if before.Active && presentationUpdate && !castPresentationRequestMatches(before, req) {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "投屏呈现目标已变化"})
		return
	}
	receiverKind := sanitizeCastReceiverKind(req.ReceiverKind)
	if before.Active && !strings.EqualFold(before.Mode, "page") && receiverKind == "tauri" && before.ReceiverKind != "tauri" && !req.PresentationSuccess {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Tauri 接收器必须在原生窗口呈现成功后登记"})
		return
	}
	if before.Active && !strings.EqualFold(before.Mode, "page") && req.PresentationSuccess && receiverKind != "tauri" {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "媒体呈现成功必须由 Tauri 接收器登记"})
		return
	}
	if before.Active && !strings.EqualFold(before.Mode, "page") && req.PresentationRetryable {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "只有网页窗口恢复可以上报可重试错误"})
		return
	}
	if before.Active && strings.EqualFold(before.Mode, "page") {
		status := before
		if presentationUpdate {
			status = a.updateCastPresentationFromReceiver(req)
		}
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusOK, status)
		return
	}
	if before.Active && before.ReceiverKind == "browser" && receiverKind == "tauri" && req.PresentationSuccess {
		if err := a.closeDedicatedCastReceiver("Tauri 接管媒体投屏"); err != nil {
			status := a.recordCastCleanupError(before.ID, fmt.Errorf("Tauri 接管前清理浏览器接收器失败：%w", err))
			a.castOpMu.Unlock()
			writeJSON(w, http.StatusConflict, status)
			return
		}
	}
	status, notifyAVTransport := a.updateCastFromReceiver(req)
	status = a.activateAutomaticCastTransition(r.Context(), before, status, "投屏自动下一条")
	if before.ReceiverKind == "browser" && before.Active && !status.Active {
		if err := a.closeDedicatedCastReceiver("投屏接收器状态切换"); err != nil {
			status = a.recordCastCleanupError(status.ID, fmt.Errorf("清理旧媒体投屏窗口失败：%w", err))
		}
	}
	a.castOpMu.Unlock()
	if notifyAVTransport {
		a.notifyDLNAEventSubscribers("AVTransport")
	}
	writeJSON(w, http.StatusOK, status)
}

func castPresentationRequestMatches(status CastStatus, req castReceiverUpdateRequest) bool {
	return status.Active &&
		status.PresentationStatus == "pending" &&
		status.PresentationSeq == req.PresentationSeq &&
		strings.TrimSpace(status.ReceiverDisplayID) == strings.TrimSpace(req.ReceiverDisplayID) &&
		status.ReceiverDisplayX == req.ReceiverDisplayX &&
		status.ReceiverDisplayY == req.ReceiverDisplayY &&
		status.ReceiverDisplayWidth == req.ReceiverDisplayWidth &&
		status.ReceiverDisplayHeight == req.ReceiverDisplayHeight
}

func (a *App) updateCastPresentationFromReceiver(req castReceiverUpdateRequest) CastStatus {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if req.PresentationError {
		a.markCastPresentationErrorLocked(errors.New(strings.TrimSpace(req.Error)), time.Now())
	} else if req.PresentationRetryable {
		now := time.Now()
		message := strings.TrimSpace(req.Error)
		a.castSession.PresentationError = message
		a.castSession.PresentationUpdatedAt = now
		a.castSession.Error = message
		a.castSession.UpdatedAt = now
	} else if req.PresentationSuccess {
		a.markCastPresentationSuccessLocked(time.Now())
		a.castNativeRestorePending = false
	}
	return a.castStatusResponseLocked()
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
	if isHostLocalRequest(r) {
		return castActor{Label: "桌面端", Local: true}, true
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
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	current := a.currentCastStatus()
	if current.CleanupPending {
		return CastStatus{}, errors.New("上一次投屏窗口清理未完成，请先停止投屏重试清理")
	}
	resolvedDisplayID, err := a.resolveCastStartDisplayTarget(ctx, prepared.ReceiverDisplayID, current)
	if err != nil {
		return CastStatus{}, err
	}
	prepared.ReceiverDisplayID = resolvedDisplayID
	now := time.Now()

	a.castMu.Lock()
	before := a.castStatusResponseLocked()
	status := a.startCastPreparedLocked(prepared, now, true)
	a.castMu.Unlock()
	a.logEvent("投屏开始：%s -> %s（%s）", origin, status.Title, status.Source)
	status = a.handoffStartedCastToDisplay(ctx, prepared.ReceiverDisplayID, status)
	status = a.activateCastTarget(ctx, before, now, status)
	a.rememberCastHistory(status, origin)
	a.notifyDLNAEventSubscribers("AVTransport")
	return status, nil
}

func (a *App) startCastPreparedLocked(prepared preparedCastStart, now time.Time, rememberPrevious bool) CastStatus {
	nextSeq := a.castSession.CommandSeq + 1
	nextPresentationSeq := a.castSession.PresentationSeq + 1
	sessionID := fmt.Sprintf("%d", now.UnixNano())
	if sessionID == a.castSession.ID {
		now = now.Add(time.Nanosecond)
		sessionID = fmt.Sprintf("%d", now.UnixNano())
	}
	receiverDisplayID := a.castSession.ReceiverDisplayID
	receiverDisplayName := a.castSession.ReceiverDisplayName
	receiverDisplayX := a.castSession.ReceiverDisplayX
	receiverDisplayY := a.castSession.ReceiverDisplayY
	receiverDisplayWidth := a.castSession.ReceiverDisplayWidth
	receiverDisplayHeight := a.castSession.ReceiverDisplayHeight
	receiverReservation := a.castReceiverReservation
	if strings.EqualFold(a.castSession.ReceiverKind, "tauri") {
		receiverReservation = "tauri"
	}
	if receiverReservation != "tauri" {
		receiverReservation = ""
	}
	receiverUpdatedAt := a.castSession.ReceiverUpdatedAt
	nativeRestorePending := a.castNativeRestorePending
	if strings.EqualFold(prepared.Mode, "page") {
		if a.castSession.Active && !strings.EqualFold(a.castSession.Mode, "page") && receiverReservation == "tauri" {
			nativeRestorePending = true
		}
	}
	if nativeRestorePending {
		receiverReservation = "tauri"
	}
	if prepared.ReceiverDisplayID != "" && prepared.ReceiverDisplayID != receiverDisplayID {
		receiverDisplayID = prepared.ReceiverDisplayID
		receiverDisplayName = ""
		receiverDisplayX = 0
		receiverDisplayY = 0
		receiverDisplayWidth = 0
		receiverDisplayHeight = 0
	}
	if rememberPrevious {
		a.pushPreviousCastLocked(a.castSession, now)
	}
	a.castReceiverReservation = receiverReservation
	a.castNativeRestorePending = nativeRestorePending
	a.castSession = CastStatus{
		Active:                true,
		ID:                    sessionID,
		URL:                   prepared.URL,
		Title:                 prepared.Title,
		Source:                prepared.Source,
		Mode:                  prepared.Mode,
		Status:                "loading",
		PresentationStatus:    "preparing",
		PresentationUpdatedAt: now,
		PresentationSeq:       nextPresentationSeq,
		ReceiverUpdatedAt:     receiverUpdatedAt,
		ReceiverDisplayID:     receiverDisplayID,
		ReceiverDisplayName:   receiverDisplayName,
		ReceiverDisplayX:      receiverDisplayX,
		ReceiverDisplayY:      receiverDisplayY,
		ReceiverDisplayWidth:  receiverDisplayWidth,
		ReceiverDisplayHeight: receiverDisplayHeight,
		StartedAt:             now,
		UpdatedAt:             now,
		ReceiverURL:           a.primaryURL + "/cast",
		Command:               "load",
		CommandSeq:            nextSeq,
	}
	return a.castStatusResponseLocked()
}

func (a *App) pushPreviousCastLocked(status CastStatus, now time.Time) {
	if !status.Active || strings.TrimSpace(status.URL) == "" {
		return
	}
	item := CastQueueItem{
		ID:                fmt.Sprintf("previous-%d", now.UnixNano()),
		URL:               status.URL,
		Title:             status.Title,
		Source:            status.Source,
		Mode:              status.Mode,
		ReceiverDisplayID: status.ReceiverDisplayID,
		AddedAt:           now,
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
	status.ReceiverURL = a.primaryURL + "/cast"
	status.CanPrevious = len(a.castBackStack) > 0
	return status
}

func (a *App) controlCast(ctx context.Context, req castControlRequest) (CastStatus, error) {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		return CastStatus{}, errors.New("投屏动作不能为空")
	}
	if action == "stop" {
		return a.stopCast("投屏控制"), nil
	}
	if action == "handoff_display" {
		return a.handoffCastToDisplay(ctx, req.TargetID)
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
	if action == "open_external" {
		status, err := a.reopenExternalCastTarget(ctx)
		if err != nil {
			return CastStatus{}, err
		}
		a.logEvent("投屏网页外部打开：%s", status.Title)
		a.notifyDLNAEventSubscribers("AVTransport")
		return status, nil
	}
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()

	a.castMu.Lock()
	if !a.castSession.Active {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前没有投屏内容")
	}
	if a.castSession.CleanupPending {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("投屏窗口清理未完成，只能先停止投屏重试清理")
	}
	a.castSession.CommandSeq++
	a.castSession.Command = action
	a.castSession.CommandValue = req.Value
	if action == "seek" {
		a.castSession.PositionSeconds = clampSeconds(req.Value)
	}
	a.castSession.Status = castStatusForAction(action, a.castSession.Status)
	a.castSession.UpdatedAt = time.Now()
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()

	browserCommandQueued := a.queueBrowserSourceCommand(action, req.Value, status)
	if !browserCommandQueued {
		if action == "next_episode" {
			if response, err := a.playQueuedCastLocked(ctx, "", "投屏控制"); err == nil {
				a.logEvent("投屏控制：%s", action)
				return response.Cast, nil
			}
		}
		if action == "prev_episode" && strings.EqualFold(status.Mode, "media") {
			previous, err := a.previousCastLocked(ctx, "投屏控制")
			if err == nil {
				a.logEvent("投屏控制：%s", action)
				return previous, nil
			}
			a.logEvent("投屏上一集降级动作失败：%v", err)
		}
		if !strings.EqualFold(status.Mode, "media") {
			if err := a.performCastFallbackControl(ctx, action); err != nil {
				a.logEvent("投屏控制降级动作失败：%s (%v)", action, err)
			}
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
	return status, nil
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
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	return a.previousCastLocked(ctx, origin)
}

func (a *App) previousCastLocked(ctx context.Context, origin string) (CastStatus, error) {
	a.castMu.Lock()
	if a.castSession.CleanupPending {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("上一次投屏窗口清理未完成，请先停止投屏重试清理")
	}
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
	before := a.castStatusResponseLocked()
	a.castMu.Unlock()
	resolvedDisplayID, err := a.resolveCastStartDisplayTarget(ctx, item.ReceiverDisplayID, before)
	if err != nil {
		return CastStatus{}, err
	}
	item.ReceiverDisplayID = resolvedDisplayID

	a.castMu.Lock()
	a.castBackStack = a.castBackStack[:last]
	now := time.Now()
	status := a.startCastPreparedLocked(preparedCastStart{
		URL:               item.URL,
		Title:             item.Title,
		Source:            item.Source,
		Mode:              item.Mode,
		ReceiverDisplayID: item.ReceiverDisplayID,
	}, now, false)
	a.castMu.Unlock()

	a.logEvent("投屏上一条：%s -> %s", origin, status.Title)
	status = a.handoffStartedCastToDisplay(ctx, item.ReceiverDisplayID, status)
	status = a.activateCastTarget(ctx, before, now, status)
	a.rememberCastHistory(status, origin)
	a.notifyDLNAEventSubscribers("AVTransport")
	return status, nil
}

func (a *App) handoffCastToDisplay(ctx context.Context, target string) (CastStatus, error) {
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	return a.handoffCastToDisplayLocked(ctx, target)
}

func (a *App) handoffCastToDisplayLocked(ctx context.Context, target string) (CastStatus, error) {
	target = sanitizeCastTargetID(target)
	if target == "" {
		return CastStatus{}, errors.New("投屏显示器不能为空")
	}

	a.castMu.RLock()
	status := a.castStatusResponseLocked()
	receiverReservation := a.castReceiverReservation
	nativeRestorePending := a.castNativeRestorePending
	a.castMu.RUnlock()
	if !status.Active {
		return CastStatus{}, errors.New("当前没有投屏内容")
	}
	if status.CleanupPending {
		return CastStatus{}, errors.New("投屏窗口清理未完成，请先停止投屏重试清理")
	}
	if strings.EqualFold(status.Mode, "page") && (status.PresentationStatus == "pending" || (nativeRestorePending && status.PresentationStatus != "presented")) {
		return CastStatus{}, errors.New("正在恢复桌面窗口，请稍后再切换网页投屏显示器")
	}
	display, err := a.describeCastDisplayTarget(ctx, target)
	if err != nil {
		return CastStatus{}, err
	}
	if castDisplayTargetMatchesStatus(display, status) && status.PresentationStatus == "presented" {
		return status, nil
	}

	var presentationError error
	tauriReceiver := status.ReceiverKind == "tauri" || receiverReservation == "tauri"
	if tauriReceiver && !strings.EqualFold(status.Mode, "page") {
		return a.recordCastDisplayTargetValueLocked(display, status.ID, true, "pending")
	}
	if strings.EqualFold(status.Mode, "page") {
		if presenter, ok := a.executor.(control.CastExternalPresenter); ok {
			if err := presenter.PresentCastExternal(context.WithoutCancel(ctx), display.ID); err != nil {
				presentationError = fmt.Errorf("呈现网页投屏窗口失败：%w", err)
			}
		} else {
			if presenter, ok := a.executor.(control.CastReceiverPresenter); ok {
				if err := presenter.PresentCastReceiver(context.WithoutCancel(ctx), display.ID); err != nil {
					presentationError = fmt.Errorf("呈现投屏窗口失败：%w", err)
				}
			}
		}
	} else {
		if presenter, ok := a.executor.(control.CastReceiverPresenter); ok {
			if err := presenter.PresentCastReceiver(context.WithoutCancel(ctx), display.ID); err != nil {
				presentationError = fmt.Errorf("呈现投屏窗口失败：%w", err)
			}
		} else if err := a.executor.SystemCommand(ctx, "window_move_display_"+display.ID); err != nil {
			presentationError = fmt.Errorf("移动投屏窗口失败：%w", err)
		}
	}
	if presentationError != nil {
		a.markCastPresentationError(status.ID, presentationError)
		return CastStatus{}, presentationError
	}
	return a.recordCastDisplayTargetValueLocked(display, status.ID, true, "presented")
}

func (a *App) recordCastDisplayTargetLocked(ctx context.Context, target, sessionID string) (CastStatus, error) {
	display, err := a.describeCastDisplayTarget(ctx, target)
	if err != nil {
		return CastStatus{}, err
	}
	return a.recordCastDisplayTargetValueLocked(display, sessionID, false, "")
}

func (a *App) recordCastDisplayTargetValueLocked(display castDisplayTarget, sessionID string, bumpPresentation bool, presentationStatus string) (CastStatus, error) {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if !a.castSession.Active || (sessionID != "" && a.castSession.ID != sessionID) {
		return CastStatus{}, errors.New("投屏会话已变化")
	}
	now := time.Now()
	a.castSession.CommandSeq++
	a.castSession.Command = "handoff_display"
	a.castSession.CommandValue = 0
	a.castSession.ReceiverDisplayID = display.ID
	a.castSession.ReceiverDisplayName = display.Name
	a.castSession.ReceiverDisplayX = display.X
	a.castSession.ReceiverDisplayY = display.Y
	a.castSession.ReceiverDisplayWidth = display.Width
	a.castSession.ReceiverDisplayHeight = display.Height
	if bumpPresentation {
		a.castSession.PresentationSeq++
	}
	switch presentationStatus {
	case "pending":
		a.markCastPresentationPendingLocked(now)
	case "presented":
		a.markCastPresentationSuccessLocked(now)
	default:
		a.castSession.UpdatedAt = now
	}
	a.logEvent("投屏移到显示器：%s", display.Name)
	return a.castStatusResponseLocked(), nil
}

func castDisplayTargetMatchesStatus(display castDisplayTarget, status CastStatus) bool {
	return strings.TrimSpace(display.ID) == strings.TrimSpace(status.ReceiverDisplayID) &&
		display.X == status.ReceiverDisplayX &&
		display.Y == status.ReceiverDisplayY &&
		display.Width == status.ReceiverDisplayWidth &&
		display.Height == status.ReceiverDisplayHeight
}

func (a *App) handoffStartedCastToDisplay(ctx context.Context, target string, fallback CastStatus) CastStatus {
	target = sanitizeCastTargetID(target)
	if target == "" {
		return fallback
	}
	status, err := a.recordCastDisplayTargetLocked(ctx, target, fallback.ID)
	if err != nil {
		a.logger.Printf("cast receiver display record failed: %v", err)
		return a.markCastPresentationError(fallback.ID, fmt.Errorf("投屏目标屏记录失败：%w", err))
	}
	return status
}

func (a *App) openExternalCastTarget(ctx context.Context, status CastStatus) error {
	if !status.Active || strings.TrimSpace(status.URL) == "" {
		return errors.New("当前没有可打开的投屏内容")
	}
	if presenter, ok := a.executor.(control.CastExternalPresenter); ok {
		return presenter.OpenCastExternal(context.WithoutCancel(ctx), status.URL, status.ReceiverDisplayID)
	}
	return a.executor.Launch(ctx, store.Launcher{
		ID:       "cast-external",
		Name:     firstNonEmpty(strings.TrimSpace(status.Title), "CAATV Cast"),
		Kind:     "url",
		Target:   status.URL,
		Category: "cast",
	})
}

func (a *App) reopenExternalCastTarget(ctx context.Context) (CastStatus, error) {
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()

	a.castMu.Lock()
	if !a.castSession.Active {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前没有可打开的投屏内容")
	}
	if a.castSession.CleanupPending {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("投屏窗口清理未完成，请先停止投屏重试清理")
	}
	if strings.EqualFold(a.castSession.Mode, "page") && a.castSession.PresentationStatus == "pending" {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("正在恢复桌面窗口，请稍后再重新打开网页投屏")
	}
	if !strings.EqualFold(a.castSession.Mode, "page") {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("只有网页投屏可以重新打开外部窗口")
	}
	a.castSession.CommandSeq++
	a.castSession.Command = "open_external"
	a.castSession.CommandValue = 0
	a.castSession.UpdatedAt = time.Now()
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()

	openError := a.openExternalCastTarget(ctx, status)
	a.castMu.Lock()
	if a.castSession.Active && a.castSession.ID == status.ID {
		if openError != nil {
			a.markCastPresentationErrorLocked(fmt.Errorf("网页投屏窗口打开失败：%w", openError), time.Now())
			if control.IsCastWindowCleanupError(openError) {
				a.castSession.CleanupPending = true
			}
		} else if a.castNativeRestorePending && a.castSession.PresentationStatus != "presented" {
			a.castSession.PresentationSeq++
			a.markCastPresentationPendingLocked(time.Now())
			a.castSession.Status = "loaded"
			a.castSession.Error = ""
		} else {
			a.markCastPresentationSuccessLocked(time.Now())
			a.castSession.Status = "loaded"
			a.castSession.Error = ""
		}
		a.castSession.UpdatedAt = time.Now()
		status = a.castStatusResponseLocked()
	}
	a.castMu.Unlock()
	if openError != nil {
		return status, openError
	}
	return status, nil
}

func (a *App) activateCastTarget(ctx context.Context, before CastStatus, now time.Time, status CastStatus) CastStatus {
	current := a.currentCastStatus()
	if !current.Active || current.ID != status.ID || current.PresentationStatus == "error" {
		return current
	}
	if before.Active && strings.EqualFold(before.Mode, "page") && !strings.EqualFold(status.Mode, "page") {
		if presenter, ok := a.executor.(control.CastExternalPresenter); ok {
			if err := presenter.CloseCastExternal(context.WithoutCancel(ctx)); err != nil {
				a.logger.Printf("previous cast page close failed: %v", err)
				return a.recordCastCleanupError(status.ID, fmt.Errorf("关闭上一网页投屏窗口失败：%w", err))
			}
		}
	}
	if !strings.EqualFold(status.Mode, "page") {
		awaitingNative, err := a.launchCastReceiverIfNeeded(ctx, before, now, status)
		if err != nil {
			return a.markCastPresentationError(status.ID, err)
		}
		if awaitingNative {
			return a.markCastPresentationPending(status.ID)
		}
		return a.currentCastStatus()
	}
	if before.ReceiverKind == "browser" {
		if err := a.closeDedicatedCastReceiver("切换到网页投屏"); err != nil {
			return a.recordCastCleanupError(status.ID, fmt.Errorf("关闭上一媒体投屏窗口失败：%w", err))
		}
	}

	nativeRestoreRequired := a.castNativeRestorePendingFor(status.ID)
	openError := a.openExternalCastTarget(context.WithoutCancel(ctx), status)
	a.castMu.Lock()
	if a.castSession.Active && a.castSession.ID == status.ID {
		if before.ReceiverKind == "browser" {
			a.castSession.ReceiverUpdatedAt = time.Time{}
		}
		a.castSession.Command = "open_external"
		a.castSession.UpdatedAt = time.Now()
		if openError != nil {
			a.markCastPresentationErrorLocked(fmt.Errorf("网页投屏窗口打开失败：%w", openError), time.Now())
			if control.IsCastWindowCleanupError(openError) {
				a.castSession.CleanupPending = true
			}
		} else if nativeRestoreRequired {
			a.markCastPresentationPendingLocked(time.Now())
			a.castSession.Status = "loaded"
			a.castSession.Error = ""
		} else {
			a.markCastPresentationSuccessLocked(time.Now())
			a.castSession.Status = "loaded"
			a.castSession.Error = ""
		}
		status = a.castStatusResponseLocked()
	}
	a.castMu.Unlock()
	if openError != nil {
		a.logger.Printf("cast page launch failed: %v", openError)
	} else {
		a.logEvent("投屏网页已在目标屏打开：%s", status.Title)
	}
	return status
}

// activateAutomaticCastTransition performs the external process/window work
// for a queued item that replaced the previous session after an ended update.
// The caller holds castOpMu so a concurrent start, stop or handoff cannot act on
// the wrong session or fixed Chromium profile.
func (a *App) activateAutomaticCastTransition(ctx context.Context, before, status CastStatus, origin string) CastStatus {
	if !status.Active || status.ID == "" || status.ID == before.ID {
		return status
	}
	now := status.StartedAt
	if now.IsZero() {
		now = time.Now()
	}
	status = a.handoffStartedCastToDisplay(ctx, status.ReceiverDisplayID, status)
	status = a.activateCastTarget(ctx, before, now, status)
	a.rememberCastHistory(status, origin)
	return status
}

func (a *App) launchCastReceiverIfNeeded(ctx context.Context, before CastStatus, now time.Time, status CastStatus) (bool, error) {
	receiverReservation := a.castReceiverReservationFor(status.ID)
	launchRequired := receiverReservation != "tauri" && shouldLaunchCastReceiver(before, now)
	launchCtx := context.WithoutCancel(ctx)
	if launchRequired {
		if err := a.openCastReceiver(launchCtx, status); err != nil {
			return false, fmt.Errorf("拉起投屏接收页失败：%w", err)
		}
		a.setActiveCastReceiverKind(status.ID, "browser")
		a.logEvent("投屏接收页已拉起：%s", firstNonEmpty(status.ReceiverURL, a.primaryURL+"/cast"))
	}
	if !launchRequired && receiverReservation == "tauri" {
		return true, nil
	}
	if !launchRequired && before.ReceiverKind == "browser" {
		a.setActiveCastReceiverKind(status.ID, "browser")
	}
	if presenter, ok := a.executor.(control.CastReceiverPresenter); ok {
		if err := presenter.PresentCastReceiver(launchCtx, status.ReceiverDisplayID); err != nil {
			return false, fmt.Errorf("投屏接收窗口前台化失败：%w", err)
		}
	} else if status.ReceiverDisplayID != "" {
		if err := a.executor.SystemCommand(launchCtx, "window_move_display_"+status.ReceiverDisplayID); err != nil {
			return false, fmt.Errorf("移动投屏窗口失败：%w", err)
		}
	}
	a.markCastPresentationSuccess(status.ID)
	return false, nil
}

func (a *App) markCastPresentationError(sessionID string, presentationError error) CastStatus {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if a.castSession.Active && a.castSession.ID == sessionID {
		a.markCastPresentationErrorLocked(presentationError, time.Now())
	}
	return a.castStatusResponseLocked()
}

func (a *App) markCastPresentationErrorLocked(presentationError error, now time.Time) {
	message := presentationError.Error()
	a.castSession.PresentationStatus = "error"
	a.castSession.PresentationError = message
	a.castSession.PresentationUpdatedAt = now
	a.castSession.Status = "error"
	a.castSession.Error = message
	a.castSession.UpdatedAt = now
}

func (a *App) recordCastCleanupError(sessionID string, cleanupError error) CastStatus {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if a.castSession.ID != sessionID {
		return a.castStatusResponseLocked()
	}
	now := time.Now()
	if a.castSession.Active {
		a.markCastPresentationErrorLocked(cleanupError, now)
	} else {
		message := cleanupError.Error()
		a.castSession.Status = "error"
		a.castSession.Error = message
		a.castSession.PresentationStatus = "error"
		a.castSession.PresentationError = message
		a.castSession.PresentationUpdatedAt = now
		a.castSession.UpdatedAt = now
	}
	a.castSession.CleanupPending = true
	return a.castStatusResponseLocked()
}

func (a *App) markCastPresentationPending(sessionID string) CastStatus {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if a.castSession.Active && a.castSession.ID == sessionID {
		a.markCastPresentationPendingLocked(time.Now())
	}
	return a.castStatusResponseLocked()
}

func (a *App) markCastPresentationPendingLocked(now time.Time) {
	previousError := a.castSession.PresentationError
	a.castSession.PresentationStatus = "pending"
	a.castSession.PresentationError = ""
	a.castSession.PresentationUpdatedAt = now
	if previousError != "" && a.castSession.Error == previousError {
		a.castSession.Error = ""
		if a.castSession.Status == "error" {
			a.castSession.Status = "loading"
		}
	}
	a.castSession.UpdatedAt = now
}

func (a *App) markCastPresentationSuccess(sessionID string) CastStatus {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if a.castSession.Active && a.castSession.ID == sessionID {
		a.markCastPresentationSuccessLocked(time.Now())
	}
	return a.castStatusResponseLocked()
}

func (a *App) markCastPresentationSuccessLocked(now time.Time) {
	previousError := a.castSession.PresentationError
	a.castSession.PresentationStatus = "presented"
	a.castSession.PresentationError = ""
	a.castSession.PresentationUpdatedAt = now
	if previousError != "" && a.castSession.Error == previousError {
		a.castSession.Error = ""
		if a.castSession.Status == "error" {
			a.castSession.Status = "loading"
		}
	}
	a.castSession.UpdatedAt = now
}

func (a *App) castReceiverReservationFor(sessionID string) string {
	a.castMu.RLock()
	defer a.castMu.RUnlock()
	if a.castSession.Active && a.castSession.ID == sessionID {
		return a.castReceiverReservation
	}
	return ""
}

func (a *App) castNativeRestorePendingFor(sessionID string) bool {
	a.castMu.RLock()
	defer a.castMu.RUnlock()
	return a.castSession.Active && a.castSession.ID == sessionID && a.castNativeRestorePending
}

func (a *App) markNativeCastRestorePendingLocked() {
	if a.castSession.Active && strings.EqualFold(a.castSession.Mode, "media") &&
		(strings.EqualFold(a.castSession.ReceiverKind, "tauri") || a.castReceiverReservation == "tauri" || a.castSession.PresentationStatus == "pending") {
		a.castNativeRestorePending = true
	}
}

func shouldLaunchCastReceiver(before CastStatus, now time.Time) bool {
	if before.ReceiverUpdatedAt.IsZero() {
		if before.ReceiverKind == "browser" && !before.StartedAt.IsZero() && now.Sub(before.StartedAt) <= castReceiverStartGrace {
			return false
		}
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
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	select {
	case <-a.done:
		return false
	default:
	}
	a.castMu.Lock()
	status, ok := a.castReceiverRecoveryTargetLocked(now)
	if ok {
		a.castReceiverRelaunchAt = now
		a.castReceiverReservation = ""
		a.castSession.PresentationSeq++
		a.castSession.PresentationStatus = "preparing"
		a.castSession.PresentationError = ""
		a.castSession.PresentationUpdatedAt = now
		a.castSession.UpdatedAt = now
		status = a.castStatusResponseLocked()
	}
	a.castMu.Unlock()
	if !ok {
		return false
	}
	if err := a.openCastReceiver(ctx, status); err != nil {
		a.markCastPresentationError(status.ID, fmt.Errorf("投屏接收页恢复失败：%w", err))
		a.logger.Printf("cast receiver auto-recover failed: %v", err)
		return false
	}
	a.setActiveCastReceiverKind(status.ID, "browser")
	if presenter, ok := a.executor.(control.CastReceiverPresenter); ok {
		if err := presenter.PresentCastReceiver(context.WithoutCancel(ctx), status.ReceiverDisplayID); err != nil {
			a.markCastPresentationError(status.ID, fmt.Errorf("投屏接收窗口恢复失败：%w", err))
			a.logger.Printf("cast receiver recovery presentation failed: %v", err)
			return false
		}
	}
	a.markCastPresentationSuccess(status.ID)
	a.logEvent("投屏接收页掉线，已自动重新拉起：%s", status.Title)
	return true
}

// castReceiverRecoveryTargetLocked decides whether the live media cast needs its
// receiver relaunched. It recovers both receivers that went silent and initial
// launches that never produced a heartbeat, with a cooldown between attempts.
// Caller holds castMu.
func (a *App) castReceiverRecoveryTargetLocked(now time.Time) (CastStatus, bool) {
	session := a.castSession
	if !session.Active || !strings.EqualFold(session.Mode, "media") {
		return CastStatus{}, false
	}
	if strings.EqualFold(session.Status, "ended") || strings.EqualFold(session.Status, "stopped") {
		return CastStatus{}, false
	}
	if session.PresentationStatus != "presented" && session.PresentationStatus != "pending" {
		return CastStatus{}, false
	}
	if a.castNativeRestorePending {
		return CastStatus{}, false
	}
	if session.ReceiverUpdatedAt.IsZero() {
		if session.StartedAt.IsZero() || now.Sub(session.StartedAt) <= castReceiverStartGrace {
			return CastStatus{}, false
		}
	} else if now.Sub(session.ReceiverUpdatedAt) <= castReceiverRecoverAfter {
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
		receiverURL = a.primaryURL + "/cast"
	}
	if parsed, err := url.Parse(receiverURL); err == nil {
		query := parsed.Query()
		if status.ID != "" {
			query.Set("caatvCast", status.ID)
		}
		if status.ReceiverDisplayID != "" {
			query.Set("caatvDisplay", status.ReceiverDisplayID)
		}
		parsed.RawQuery = query.Encode()
		receiverURL = parsed.String()
	}
	return a.executor.Launch(ctx, store.Launcher{
		ID:       "cast-receiver",
		Name:     "CAATV Cast Receiver",
		Kind:     "url",
		Target:   receiverURL,
		Category: "cast",
	})
}

func (a *App) updateCastFromReceiver(req castReceiverUpdateRequest) (CastStatus, bool) {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	receiverKind := sanitizeCastReceiverKind(req.ReceiverKind)
	receiverStatus := sanitizeCastStatus(req.Status)
	if receiverStatus == "idle" && receiverKind == "" {
		receiverKind = "browser"
	}
	if !a.castSession.Active {
		if receiverStatus == "offline" && receiverKind != "" && receiverKind == a.castSession.ReceiverKind {
			a.castSession.ReceiverKind = ""
			a.castReceiverReservation = ""
			a.castSession.ReceiverUpdatedAt = time.Time{}
			a.castSession.UpdatedAt = time.Now()
			return a.castStatusResponseLocked(), false
		}
		if receiverStatus == "idle" && shouldAcceptIdleCastReceiver(a.castSession, receiverKind, time.Now()) {
			a.castSession.Status = "idle"
			a.castSession.ReceiverKind = receiverKind
			a.castReceiverReservation = ""
			if req.NativeRestoreComplete {
				a.castNativeRestorePending = false
			}
			a.castSession.ReceiverUpdatedAt = time.Now()
			a.castSession.ReceiverURL = a.primaryURL + "/cast"
			a.castSession.UpdatedAt = a.castSession.ReceiverUpdatedAt
		}
		return a.castStatusResponseLocked(), false
	}
	if req.ID == "" && receiverStatus == "idle" {
		return a.castStatusResponseLocked(), false
	}
	if req.ID != "" && req.ID != a.castSession.ID {
		return a.castStatusResponseLocked(), false
	}
	if strings.EqualFold(a.castSession.Mode, "page") {
		return a.castStatusResponseLocked(), false
	}
	if a.castSession.CleanupPending {
		return a.castStatusResponseLocked(), false
	}
	if receiverStatus == "offline" {
		if receiverKind != "" && receiverKind == a.castSession.ReceiverKind {
			a.castSession.ReceiverKind = ""
			a.castReceiverReservation = ""
			a.castSession.ReceiverUpdatedAt = time.Time{}
			a.castSession.UpdatedAt = time.Now()
		}
		return a.castStatusResponseLocked(), false
	}
	if !shouldAcceptActiveCastReceiver(a.castSession.ReceiverKind, a.castReceiverReservation, receiverKind) {
		return a.castStatusResponseLocked(), false
	}

	before := a.castStatusResponseLocked()
	status := receiverStatus
	if status != "" {
		a.castSession.Status = status
	}
	if receiverKind != "" {
		a.castSession.ReceiverKind = receiverKind
		a.castReceiverReservation = ""
		if receiverKind == "tauri" && req.PresentationSuccess {
			a.markCastPresentationSuccessLocked(time.Now())
			a.castNativeRestorePending = false
		}
	}
	if receiverError := strings.TrimSpace(req.Error); req.PresentationError && receiverError != "" {
		a.markCastPresentationErrorLocked(errors.New(receiverError), time.Now())
	} else if receiverError != "" {
		a.castSession.Error = receiverError
	} else if (status == "playing" || status == "loaded") && a.castSession.PresentationStatus != "error" {
		a.castSession.Error = ""
	}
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
	a.castSession.UpdatedAt = time.Now()
	a.castSession.ReceiverUpdatedAt = a.castSession.UpdatedAt
	if status == "stopped" || status == "ended" {
		a.markNativeCastRestorePendingLocked()
	}
	if status == "stopped" && strings.EqualFold(a.castSession.Mode, "media") {
		a.castSession.Active = false
		a.castSession.Error = firstNonEmpty(a.castSession.Error, "投屏接收页已关闭")
		a.castSession.CommandSeq++
		a.castSession.Command = "stop"
		a.castSession.ReceiverKind = ""
		a.castSession.ReceiverUpdatedAt = time.Time{}
		a.castReceiverReservation = ""
	}
	if status == "ended" && len(a.castQueue) > 0 {
		previousTitle := a.castSession.Title
		next := a.popQueuedCastLocked(0)
		a.startCastPreparedLocked(preparedCastStart{
			URL:               next.URL,
			Title:             next.Title,
			Source:            next.Source,
			Mode:              next.Mode,
			ReceiverDisplayID: next.ReceiverDisplayID,
		}, time.Now(), true)
		a.logEvent("投屏自动下一条：%s -> %s", previousTitle, a.castSession.Title)
	} else if status == "ended" && strings.EqualFold(a.castSession.Mode, "media") {
		a.castSession.Active = false
		a.castSession.CommandSeq++
		a.castSession.Command = "stop"
		a.castSession.ReceiverKind = ""
		a.castSession.ReceiverUpdatedAt = time.Time{}
		a.castReceiverReservation = ""
	}
	return a.castStatusResponseLocked(), castReceiverUpdateShouldNotifyAVTransport(before, a.castSession)
}

func shouldAcceptIdleCastReceiver(_ CastStatus, receiverKind string, _ time.Time) bool {
	return receiverKind == "tauri"
}

func shouldAcceptActiveCastReceiver(currentKind, reservedKind, receiverKind string) bool {
	if currentKind == "" && reservedKind == "tauri" && receiverKind != "" && receiverKind != "tauri" {
		return false
	}
	if currentKind == "" || receiverKind == "" || currentKind == receiverKind {
		return true
	}
	return receiverKind == "tauri"
}

func (a *App) setActiveCastReceiverKind(id, receiverKind string) {
	receiverKind = sanitizeCastReceiverKind(receiverKind)
	if receiverKind == "" {
		return
	}
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if a.castSession.Active && a.castSession.ID == id {
		a.castSession.ReceiverKind = receiverKind
		a.castReceiverReservation = ""
	}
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
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	a.castMu.Lock()
	wasActive := a.castSession.Active
	sessionID := a.castSession.ID
	title := a.castSession.Title
	a.markNativeCastRestorePendingLocked()
	nativeRestorePending := a.castNativeRestorePending
	if a.castSession.Active {
		a.logEvent("投屏停止：%s -> %s", origin, title)
	}
	a.castBackStack = nil
	a.castSession.CommandSeq++
	a.castSession.Command = "stop"
	a.castSession.Active = false
	a.castSession.Status = "stopped"
	a.castSession.Error = ""
	a.castSession.PresentationStatus = "stopped"
	a.castSession.PresentationError = ""
	a.castSession.PresentationUpdatedAt = time.Now()
	a.castSession.CleanupPending = false
	a.castSession.PositionSeconds = 0
	a.castSession.DurationSeconds = 0
	a.castSession.PlaybackRate = 0
	a.castSession.ReceiverDisplayID = ""
	a.castSession.ReceiverDisplayName = ""
	a.castSession.ReceiverDisplayX = 0
	a.castSession.ReceiverDisplayY = 0
	a.castSession.ReceiverDisplayWidth = 0
	a.castSession.ReceiverDisplayHeight = 0
	a.castSession.ReceiverKind = ""
	a.castReceiverReservation = ""
	a.castNativeRestorePending = nativeRestorePending
	a.castSession.ReceiverUpdatedAt = time.Time{}
	a.castSession.UpdatedAt = time.Now()
	a.castSession.ReceiverURL = a.primaryURL + "/cast"
	a.castMu.Unlock()
	var cleanupError error
	if presenter, ok := a.executor.(control.CastExternalPresenter); ok {
		if err := presenter.CloseCastExternal(context.Background()); err != nil {
			a.logger.Printf("cast page close failed: %v", err)
			cleanupError = fmt.Errorf("关闭网页投屏窗口失败：%w", err)
		}
	}
	if err := a.closeDedicatedCastReceiver("停止投屏"); err != nil {
		cleanupError = fmt.Errorf("关闭媒体投屏窗口失败：%w", err)
	}
	if cleanupError != nil {
		a.castMu.Lock()
		if a.castSession.ID == sessionID && !a.castSession.Active {
			now := time.Now()
			a.castSession.Status = "error"
			a.castSession.Error = cleanupError.Error()
			a.castSession.PresentationStatus = "error"
			a.castSession.PresentationError = cleanupError.Error()
			a.castSession.PresentationUpdatedAt = now
			a.castSession.UpdatedAt = now
			a.castSession.CleanupPending = true
		}
		a.castMu.Unlock()
	}
	if wasActive {
		a.notifyDLNAEventSubscribers("AVTransport")
	}
	return a.currentCastStatus()
}

func (a *App) closeDedicatedCastReceiver(reason string) error {
	closer, ok := a.executor.(control.CastReceiverCloser)
	if !ok {
		return nil
	}
	if err := closer.CloseCastReceiver(context.Background()); err != nil {
		a.logger.Printf("cast receiver cleanup failed (%s): %v", reason, err)
		return err
	}
	return nil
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
	now := time.Now()

	a.castMu.Lock()
	if len(a.castQueue) >= maxCastQueueItems {
		a.castMu.Unlock()
		return CastQueueResponse{}, fmt.Errorf("待播队列最多 %d 条", maxCastQueueItems)
	}
	for _, item := range a.castQueue {
		if item.URL == prepared.URL {
			a.castMu.Unlock()
			return CastQueueResponse{}, errors.New("待播队列已有这个链接")
		}
	}
	a.castQueue = append(a.castQueue, CastQueueItem{
		ID:                fmt.Sprintf("%d", now.UnixNano()),
		URL:               prepared.URL,
		Title:             prepared.Title,
		Source:            prepared.Source,
		Mode:              prepared.Mode,
		ReceiverDisplayID: prepared.ReceiverDisplayID,
		AddedAt:           now,
	})
	queue := a.castQueueResponseLocked()
	a.castMu.Unlock()
	a.logEvent("投屏加入队列：%s -> %s", origin, prepared.Title)
	a.rememberCastHistory(CastStatus{
		URL:               prepared.URL,
		Title:             prepared.Title,
		Source:            prepared.Source,
		Mode:              prepared.Mode,
		ReceiverDisplayID: prepared.ReceiverDisplayID,
	}, origin)
	return queue, nil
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
	item := a.popQueuedCastLocked(index)
	a.logEvent("投屏移出队列：%s -> %s", origin, item.Title)
	return a.castQueueResponseLocked(), nil
}

func (a *App) clearCastQueue(origin string) CastQueueResponse {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	count := len(a.castQueue)
	a.castQueue = nil
	if count > 0 {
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
		a.logEvent("投屏队列顺序已更新：%s", origin)
	}
	return a.castQueueResponseLocked(), nil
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
		a.castQueue[index].ReceiverDisplayID = receiverDisplayID
		a.logEvent("待播目标屏已更新：%s -> %s", origin, firstNonEmpty(receiverDisplayID, "自动"))
	}
	return a.castQueueResponseLocked(), nil
}

func (a *App) playQueuedCast(ctx context.Context, id string, origin string) (CastQueuePlayResponse, error) {
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	return a.playQueuedCastLocked(ctx, id, origin)
}

func (a *App) playQueuedCastLocked(ctx context.Context, id string, origin string) (CastQueuePlayResponse, error) {
	id = strings.TrimSpace(id)
	a.castMu.Lock()
	if a.castSession.CleanupPending {
		a.castMu.Unlock()
		return CastQueuePlayResponse{}, errors.New("上一次投屏窗口清理未完成，请先停止投屏重试清理")
	}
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
	before := a.castStatusResponseLocked()
	item := a.castQueue[index]
	resolvedDisplayID, err := a.resolveCastStartDisplayTarget(ctx, item.ReceiverDisplayID, before)
	if err != nil {
		a.castMu.Unlock()
		return CastQueuePlayResponse{}, err
	}
	item.ReceiverDisplayID = resolvedDisplayID

	a.popQueuedCastLocked(index)
	now := time.Now()
	status := a.startCastPreparedLocked(preparedCastStart{
		URL:               item.URL,
		Title:             item.Title,
		Source:            item.Source,
		Mode:              item.Mode,
		ReceiverDisplayID: item.ReceiverDisplayID,
	}, now, true)
	queue := a.castQueueResponseLocked()
	a.castMu.Unlock()
	a.logEvent("投屏播放队列：%s -> %s", origin, status.Title)
	status = a.handoffStartedCastToDisplay(ctx, item.ReceiverDisplayID, status)
	status = a.activateCastTarget(ctx, before, now, status)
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
		ReceiverDisplayID: status.ReceiverDisplayID,
	}); err != nil {
		a.logger.Printf("remember cast history failed: %v", err)
	}
	if _, err := a.store.MarkCastFavoriteUsed(status.URL); err != nil {
		a.logger.Printf("mark cast favorite used failed: %v", err)
	}
}

func (a *App) currentCastQueue() CastQueueResponse {
	a.castMu.RLock()
	defer a.castMu.RUnlock()
	return CastQueueResponse{
		Items: cloneCastQueue(a.castQueue),
		Max:   maxCastQueueItems,
	}
}

func (a *App) castQueueResponseLocked() CastQueueResponse {
	return CastQueueResponse{
		Items: cloneCastQueue(a.castQueue),
		Max:   maxCastQueueItems,
	}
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

type castDisplayTarget struct {
	ID     string
	Name   string
	X      int
	Y      int
	Width  int
	Height int
}

func (a *App) resolveCastStartDisplayTarget(ctx context.Context, requested string, inherited CastStatus) (string, error) {
	requested = sanitizeCastTargetID(requested)
	if requested != "" {
		display, err := a.describeCastDisplayTarget(ctx, requested)
		if err != nil {
			return "", err
		}
		return display.ID, nil
	}
	inheritedID := sanitizeCastTargetID(inherited.ReceiverDisplayID)
	if inheritedID == "" {
		return "", nil
	}
	if display, err := a.describeCastDisplayTarget(ctx, inheritedID); err == nil {
		return display.ID, nil
	} else {
		a.logger.Printf("inherited cast display is stale, falling back to primary: %v", err)
	}
	displays, displayError := a.displaySnapshot(ctx)
	if displayError != "" {
		return "", fmt.Errorf("旧投屏显示器已失效，且无法读取当前显示器：%s", displayError)
	}
	if len(displays) == 0 {
		return "", errors.New("旧投屏显示器已失效，当前没有可用显示器")
	}
	fallback := displays[0]
	for _, display := range displays {
		if display.Primary {
			fallback = display
			break
		}
	}
	fallbackID := castDisplayTargetFromInfo(fallback).ID
	if fallbackID == "" {
		return "", errors.New("旧投屏显示器已失效，当前主显示器缺少稳定标识")
	}
	return fallbackID, nil
}

func (a *App) describeCastDisplayTarget(ctx context.Context, target string) (castDisplayTarget, error) {
	displays, displayError := a.displaySnapshot(ctx)
	if displayError != "" {
		return castDisplayTarget{}, fmt.Errorf("读取投屏显示器失败：%s", displayError)
	}
	for _, display := range displays {
		if castDisplayMatches(display, target) {
			return castDisplayTargetFromInfo(display), nil
		}
	}
	return castDisplayTarget{}, fmt.Errorf("找不到投屏显示器 %s，请刷新显示器列表", strings.ToUpper(target))
}

func castDisplayTargetFromInfo(display control.DisplayInfo) castDisplayTarget {
	id := display.ID
	if id == "" && display.Index > 0 {
		id = fmt.Sprintf("display-%d", display.Index)
	}
	return castDisplayTarget{
		ID:     id,
		Name:   castDisplayLabel(display),
		X:      display.X,
		Y:      display.Y,
		Width:  display.Width,
		Height: display.Height,
	}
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
	return preparedCastStart{
		URL:               normalizedURL,
		Title:             title,
		Source:            source,
		Mode:              mode,
		ReceiverDisplayID: receiverDisplayID,
	}, nil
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
	case "resume", "play_pause", "seek", "seek_back", "seek_forward", "prev_episode", "next_episode", "speed_down", "speed_reset", "speed_up":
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

func sanitizeCastStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "idle", "loading", "loaded", "playing", "paused", "ended", "stopped", "error", "offline":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return ""
	}
}

func sanitizeCastReceiverKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "tauri", "browser":
		return strings.ToLower(strings.TrimSpace(kind))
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
