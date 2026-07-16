package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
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
	Active                 bool                  `json:"active"`
	ID                     string                `json:"id,omitempty"`
	URL                    string                `json:"url,omitempty"`
	Title                  string                `json:"title,omitempty"`
	Source                 string                `json:"source,omitempty"`
	Mode                   string                `json:"mode,omitempty"`
	ContentType            string                `json:"contentType,omitempty"`
	Status                 string                `json:"status,omitempty"`
	Error                  string                `json:"error,omitempty"`
	PresentationStatus     string                `json:"presentationStatus,omitempty"`
	PresentationError      string                `json:"presentationError,omitempty"`
	PresentationUpdatedAt  time.Time             `json:"presentationUpdatedAt,omitempty"`
	PresentationSeq        int                   `json:"presentationSeq,omitempty"`
	CleanupPending         bool                  `json:"cleanupPending,omitempty"`
	PositionSeconds        float64               `json:"positionSeconds,omitempty"`
	DurationSeconds        float64               `json:"durationSeconds,omitempty"`
	PlaybackRate           float64               `json:"playbackRate,omitempty"`
	ReceiverPlaybackEngine string                `json:"receiverPlaybackEngine,omitempty"`
	ReceiverMuted          *bool                 `json:"receiverMuted,omitempty"`
	ReceiverVolume         *float64              `json:"receiverVolume,omitempty"`
	ReceiverSoundBlocked   *bool                 `json:"receiverSoundBlocked,omitempty"`
	ReceiverKind           string                `json:"receiverKind,omitempty"`
	ReceiverDisplayID      string                `json:"receiverDisplayId,omitempty"`
	ReceiverDisplayName    string                `json:"receiverDisplayName,omitempty"`
	ReceiverDisplayX       int                   `json:"receiverDisplayX,omitempty"`
	ReceiverDisplayY       int                   `json:"receiverDisplayY,omitempty"`
	ReceiverDisplayWidth   int                   `json:"receiverDisplayWidth,omitempty"`
	ReceiverDisplayHeight  int                   `json:"receiverDisplayHeight,omitempty"`
	ReceiverUpdatedAt      time.Time             `json:"receiverUpdatedAt,omitempty"`
	CanPrevious            bool                  `json:"canPrevious,omitempty"`
	StartedAt              time.Time             `json:"startedAt,omitempty"`
	UpdatedAt              time.Time             `json:"updatedAt,omitempty"`
	ReceiverURL            string                `json:"receiverURL,omitempty"`
	Command                string                `json:"command,omitempty"`
	CommandValue           float64               `json:"commandValue,omitempty"`
	CommandSeq             int                   `json:"commandSeq,omitempty"`
	PageInputBinding       *CastPageInputBinding `json:"pageInputBinding,omitempty"`
}

type CastPageInputBinding struct {
	CastID                 string    `json:"castId"`
	PresentationSeq        int       `json:"presentationSeq"`
	ProfilePath            string    `json:"profilePath"`
	ExecutablePath         string    `json:"executablePath"`
	ProcessID              uint32    `json:"processId"`
	ProcessCreatedFileTime uint64    `json:"processCreatedFileTime"`
	WindowHandle           uint64    `json:"windowHandle"`
	WindowX                int       `json:"windowX"`
	WindowY                int       `json:"windowY"`
	WindowWidth            int       `json:"windowWidth"`
	WindowHeight           int       `json:"windowHeight"`
	DisplayID              string    `json:"displayId"`
	DisplayX               int       `json:"displayX"`
	DisplayY               int       `json:"displayY"`
	DisplayWidth           int       `json:"displayWidth"`
	DisplayHeight          int       `json:"displayHeight"`
	BoundAt                time.Time `json:"boundAt"`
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
	castReceiverLoadingTimeout  = 30 * time.Second
	castReceiverErrorGrace      = 2 * time.Second
	castCleanupTargetPage       = "page"
	castCleanupTargetReceiver   = "receiver"
)

var errCastSessionChanged = errors.New("投屏会话已变化，请刷新后重试")

var errCastPagePresentationPending = errors.New("网页投屏窗口仍在呈现中（可能正在恢复桌面窗口），只能先停止投屏")

type CastQueueItem struct {
	ID                string    `json:"id"`
	URL               string    `json:"url"`
	Title             string    `json:"title,omitempty"`
	Source            string    `json:"source,omitempty"`
	Mode              string    `json:"mode,omitempty"`
	ContentType       string    `json:"contentType,omitempty"`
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

type castSessionExpectation struct {
	active bool
	id     string
}

type castStartRequest struct {
	URL               string `json:"url"`
	Title             string `json:"title"`
	Source            string `json:"source"`
	Mode              string `json:"mode"`
	ContentType       string `json:"contentType"`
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
	ID       string  `json:"id,omitempty"`
	Action   string  `json:"action"`
	Value    float64 `json:"value,omitempty"`
	TargetID string  `json:"targetId,omitempty"`
}

type castStopRequest struct {
	ID string `json:"id"`
}

type castReceiverUpdateRequest struct {
	ID                         string                            `json:"id,omitempty"`
	ReceiverKind               string                            `json:"receiverKind,omitempty"`
	Status                     string                            `json:"status,omitempty"`
	Error                      string                            `json:"error,omitempty"`
	PresentationError          bool                              `json:"presentationError,omitempty"`
	PresentationSuccess        bool                              `json:"presentationSuccess,omitempty"`
	PresentationRetryable      bool                              `json:"presentationRetryable,omitempty"`
	NativeRestoreComplete      bool                              `json:"nativeRestoreComplete,omitempty"`
	PresentationSeq            int                               `json:"presentationSeq,omitempty"`
	ReceiverDisplayID          string                            `json:"receiverDisplayId,omitempty"`
	ReceiverDisplayX           int                               `json:"receiverDisplayX,omitempty"`
	ReceiverDisplayY           int                               `json:"receiverDisplayY,omitempty"`
	ReceiverDisplayWidth       int                               `json:"receiverDisplayWidth,omitempty"`
	ReceiverDisplayHeight      int                               `json:"receiverDisplayHeight,omitempty"`
	PositionSeconds            *float64                          `json:"positionSeconds,omitempty"`
	DurationSeconds            *float64                          `json:"durationSeconds,omitempty"`
	PlaybackRate               *float64                          `json:"playbackRate,omitempty"`
	ContentReadyHeartbeat      bool                              `json:"contentReadyHeartbeat,omitempty"`
	ReceiverMediaEvidence      *castReceiverMediaEvidenceRequest `json:"receiverMediaEvidence,omitempty"`
	ClearReceiverMediaEvidence bool                              `json:"clearReceiverMediaEvidence,omitempty"`
	// Legacy fields are retained only so mixed-version receivers fail closed
	// instead of silently producing a partial, cross-generation snapshot.
	ReceiverPlaybackEngine *string  `json:"receiverPlaybackEngine,omitempty"`
	ReceiverMuted          *bool    `json:"receiverMuted,omitempty"`
	ReceiverVolume         *float64 `json:"receiverVolume,omitempty"`
}

type castAcceptanceReceiverLeaseRequest struct {
	Action       string `json:"action"`
	ReceiverKind string `json:"receiverKind,omitempty"`
	TTLSeconds   int    `json:"ttlSeconds,omitempty"`
	Token        string `json:"token,omitempty"`
}

type castAcceptanceReceiverLeaseResponse struct {
	Token        string    `json:"token"`
	ReceiverKind string    `json:"receiverKind"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

type castReceiverMediaEvidenceRequest struct {
	PlaybackEngine string   `json:"playbackEngine"`
	Muted          *bool    `json:"muted"`
	Volume         *float64 `json:"volume"`
	SoundBlocked   *bool    `json:"soundBlocked"`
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
	ContentType       string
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
		ContentType:       prepared.ContentType,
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
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if strings.TrimSpace(req.ID) == "" && action != "queue_next" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "投屏会话 ID 不能为空"})
		return
	}
	timeout := 5 * time.Second
	if action == "rebind_page" {
		// Windows may need one presentation retry plus a fresh process/window
		// identity query before it can return the point-in-time binding evidence.
		timeout = 12 * time.Second
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	status, err := a.controlCast(ctx, req)
	if err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, errCastSessionChanged) {
			code = http.StatusConflict
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *App) handleCastAcceptanceReceiverLease(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLoopbackRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if mediaType := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0])); mediaType != "application/json" {
		http.Error(w, "content type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	var req castAcceptanceReceiverLeaseRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求只能包含一个 JSON 对象"})
		return
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()

	now := time.Now()
	a.castMu.Lock()
	defer a.castMu.Unlock()
	a.castAcceptanceBrowserLeaseActiveLocked(now)

	switch action {
	case "acquire":
		if sanitizeCastReceiverKind(req.ReceiverKind) != "browser" || strings.TrimSpace(req.ReceiverKind) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "验收接收器只能选择 browser"})
			return
		}
		if req.TTLSeconds < 15 || req.TTLSeconds > 1800 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "验收接收器租约必须介于 15 到 1800 秒"})
			return
		}
		if strings.TrimSpace(req.Token) != "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "获取租约时不能携带 token"})
			return
		}
		if a.castAcceptanceBrowserLeaseToken != "" {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "已有验收接收器租约"})
			return
		}
		if a.castSession.Active || a.castSession.CleanupPending {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "获取验收接收器租约前必须停止并清理当前投屏"})
			return
		}
		if a.castNativeRestorePending {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "原生投屏窗口仍在恢复，暂不能切换验收接收器"})
			return
		}
		token, err := newCastAcceptanceReceiverLeaseToken()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "无法创建验收接收器租约"})
			return
		}
		expiresAt := now.Add(time.Duration(req.TTLSeconds) * time.Second)
		a.castAcceptanceBrowserLeaseToken = token
		a.castAcceptanceBrowserLeaseUntil = expiresAt
		// Do not let a fresh idle Tauri heartbeat captured before acquisition
		// shorten the browser receiver's startup path. The native shell itself is
		// not stopped and may register again immediately after release.
		a.castSession.ReceiverKind = ""
		a.castSession.ReceiverUpdatedAt = time.Time{}
		a.clearCastReceiverMediaEvidenceLocked()
		a.castReceiverReservation = ""
		writeJSON(w, http.StatusOK, castAcceptanceReceiverLeaseResponse{
			Token:        token,
			ReceiverKind: "browser",
			ExpiresAt:    expiresAt,
		})
	case "release":
		token := strings.TrimSpace(req.Token)
		if token == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "释放验收接收器租约必须携带 token"})
			return
		}
		if strings.TrimSpace(req.ReceiverKind) != "" || req.TTLSeconds != 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "释放租约不能改变接收器类型或时长"})
			return
		}
		if a.castAcceptanceBrowserLeaseToken == "" ||
			subtle.ConstantTimeCompare([]byte(token), []byte(a.castAcceptanceBrowserLeaseToken)) != 1 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "验收接收器租约已失效或 token 不匹配"})
			return
		}
		a.castAcceptanceBrowserLeaseToken = ""
		a.castAcceptanceBrowserLeaseUntil = time.Time{}
		writeJSON(w, http.StatusOK, map[string]any{
			"released":     true,
			"receiverKind": "browser",
		})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "不支持的验收接收器租约动作"})
	}
}

func newCastAcceptanceReceiverLeaseToken() (string, error) {
	buffer := make([]byte, 24)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}

// Caller holds castMu for writes. Expiry is checked wherever the lease can
// influence receiver ownership so a crashed acceptance runner self-recovers.
func (a *App) castAcceptanceBrowserLeaseActiveLocked(now time.Time) bool {
	if a.castAcceptanceBrowserLeaseToken == "" {
		return false
	}
	if a.castAcceptanceBrowserLeaseUntil.IsZero() || !now.Before(a.castAcceptanceBrowserLeaseUntil) {
		a.castAcceptanceBrowserLeaseToken = ""
		a.castAcceptanceBrowserLeaseUntil = time.Time{}
		return false
	}
	return true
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
	if req.ReceiverPlaybackEngine != nil || req.ReceiverMuted != nil || req.ReceiverVolume != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "接收器媒体证据必须使用原子快照"})
		return
	}
	if req.ReceiverMediaEvidence != nil && req.ClearReceiverMediaEvidence {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "接收器媒体证据不能同时设置和清空"})
		return
	}
	if evidence := req.ReceiverMediaEvidence; evidence != nil {
		if sanitizeCastReceiverPlaybackEngine(evidence.PlaybackEngine) == "" || evidence.Muted == nil || evidence.Volume == nil ||
			math.IsNaN(*evidence.Volume) || math.IsInf(*evidence.Volume, 0) || *evidence.Volume < 0 || *evidence.Volume > 1 ||
			(evidence.SoundBlocked != nil && *evidence.SoundBlocked && !*evidence.Muted) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "接收器媒体证据快照不完整或无效"})
			return
		}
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
	if before.Active && !strings.EqualFold(before.Mode, "page") && presentationUpdate &&
		(req.ReceiverMediaEvidence != nil || req.ClearReceiverMediaEvidence) {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "呈现结果不能携带播放证据"})
		return
	}
	receiverKind := sanitizeCastReceiverKind(req.ReceiverKind)
	if before.Active && !strings.EqualFold(before.Mode, "page") {
		if receiverKind == "" {
			a.castOpMu.Unlock()
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "媒体接收器类型不能为空"})
			return
		}
		if req.PresentationSeq != before.PresentationSeq {
			a.castOpMu.Unlock()
			writeJSON(w, http.StatusConflict, map[string]string{"error": "投屏接收呈现序号已变化"})
			return
		}
		reservation := a.castReceiverReservationFor(before.ID)
		if req.ContentReadyHeartbeat {
			if receiverKind != "tauri" || before.PresentationStatus != "pending" ||
				!shouldAcceptActiveCastReceiver(before.ReceiverKind, reservation, receiverKind) || !castContentReadyHeartbeatShapeValid(req) {
				a.castOpMu.Unlock()
				writeJSON(w, http.StatusConflict, map[string]string{"error": "投屏内容就绪心跳与当前呈现目标不匹配"})
				return
			}
			status := a.currentCastStatus()
			a.castOpMu.Unlock()
			writeJSON(w, http.StatusOK, status)
			return
		}
		if !presentationUpdate && req.ReceiverMediaEvidence == nil && !req.ClearReceiverMediaEvidence {
			a.castOpMu.Unlock()
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "媒体接收器状态必须携带完整证据快照或显式清空"})
			return
		}
		if !shouldAcceptActiveCastReceiver(before.ReceiverKind, reservation, receiverKind) {
			a.castOpMu.Unlock()
			writeJSON(w, http.StatusConflict, map[string]string{"error": "投屏接收器所有权已变化"})
			return
		}
	} else if req.ContentReadyHeartbeat {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "当前没有等待内容就绪的媒体投屏"})
		return
	} else if req.ReceiverMediaEvidence != nil || req.ClearReceiverMediaEvidence {
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "当前投屏不接受媒体证据"})
		return
	}
	if before.Active && !strings.EqualFold(before.Mode, "page") && receiverKind == "tauri" && before.ReceiverKind != "tauri" &&
		!req.PresentationSuccess && !req.PresentationError {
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
			if req.PresentationSuccess && a.castNativeRestorePendingFor(before.ID) {
				status = a.openPageAfterNativeRestore(r.Context(), before)
			} else {
				status = a.updateCastPresentationFromReceiver(req)
			}
		}
		a.castOpMu.Unlock()
		writeJSON(w, http.StatusOK, status)
		return
	}
	status, notifyAVTransport := a.updateCastFromReceiver(req)
	status = a.activateAutomaticCastTransition(r.Context(), before, status, "投屏自动下一条")
	if before.ReceiverKind == "browser" && before.Active && !status.Active {
		if err := a.closeDedicatedCastReceiver("投屏接收器状态切换"); err != nil {
			status = a.recordCastCleanupError(status.ID, fmt.Errorf("清理旧媒体投屏窗口失败：%w", err), castCleanupTargetReceiver)
		}
	}
	a.castOpMu.Unlock()
	if notifyAVTransport {
		a.notifyDLNAEventSubscribers("AVTransport")
	}
	writeJSON(w, http.StatusOK, status)
}

func castPresentationRequestMatches(status CastStatus, req castReceiverUpdateRequest) bool {
	presentationStateMatches := status.PresentationStatus == "pending" ||
		(req.PresentationError && status.PresentationStatus == "presented")
	return status.Active &&
		presentationStateMatches &&
		status.PresentationSeq == req.PresentationSeq &&
		strings.TrimSpace(status.ReceiverDisplayID) == strings.TrimSpace(req.ReceiverDisplayID) &&
		status.ReceiverDisplayX == req.ReceiverDisplayX &&
		status.ReceiverDisplayY == req.ReceiverDisplayY &&
		status.ReceiverDisplayWidth == req.ReceiverDisplayWidth &&
		status.ReceiverDisplayHeight == req.ReceiverDisplayHeight
}

func castContentReadyHeartbeatShapeValid(req castReceiverUpdateRequest) bool {
	return sanitizeCastStatus(req.Status) == "loading" &&
		strings.TrimSpace(req.Error) == "" &&
		!req.PresentationError && !req.PresentationSuccess && !req.PresentationRetryable && !req.NativeRestoreComplete &&
		strings.TrimSpace(req.ReceiverDisplayID) == "" && req.ReceiverDisplayX == 0 && req.ReceiverDisplayY == 0 &&
		req.ReceiverDisplayWidth == 0 && req.ReceiverDisplayHeight == 0 &&
		req.PositionSeconds == nil && req.DurationSeconds == nil && req.PlaybackRate == nil &&
		req.ReceiverMediaEvidence == nil && !req.ClearReceiverMediaEvidence &&
		req.ReceiverPlaybackEngine == nil && req.ReceiverMuted == nil && req.ReceiverVolume == nil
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

// openPageAfterNativeRestore completes a media-to-page transition in the only
// safe z-order: first let Tauri restore the desktop shell, then open and verify
// the dedicated page HWND. The caller holds castOpMu and has already validated
// the presentation generation carried by the restore acknowledgement.
func (a *App) openPageAfterNativeRestore(ctx context.Context, expected CastStatus) CastStatus {
	a.castMu.Lock()
	if !a.castSession.Active || a.castSession.ID != expected.ID ||
		a.castSession.PresentationSeq != expected.PresentationSeq ||
		!strings.EqualFold(a.castSession.Mode, "page") || !a.castNativeRestorePending {
		status := a.castStatusResponseLocked()
		a.castMu.Unlock()
		return status
	}
	a.castNativeRestorePending = false
	a.castSession.CommandSeq++
	a.castSession.Command = "open_external"
	a.castSession.CommandValue = 0
	a.castSession.Status = "loading"
	a.castSession.UpdatedAt = time.Now()
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()

	openError := a.openExternalCastTarget(context.WithoutCancel(ctx), status)
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if !a.castSession.Active || a.castSession.ID != status.ID ||
		a.castSession.PresentationSeq != status.PresentationSeq ||
		!strings.EqualFold(a.castSession.Mode, "page") {
		return a.castStatusResponseLocked()
	}
	now := time.Now()
	if openError != nil {
		a.markCastPresentationErrorLocked(fmt.Errorf("网页投屏窗口打开失败：%w", openError), now)
		if control.IsCastWindowCleanupError(openError) {
			a.castSession.CleanupPending = true
			a.castPageCleanupPending = true
		}
	} else {
		a.markCastPresentationSuccessLocked(now)
		a.castSession.Status = "loaded"
		a.castSession.Error = ""
	}
	a.castSession.UpdatedAt = now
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
	var req castStopRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if strings.TrimSpace(req.ID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "投屏会话 ID 不能为空"})
		return
	}
	status, err := a.stopCastExpected(actor.Label, req.ID)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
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
	if strings.EqualFold(prepared.Mode, "media") && a.castAcceptanceBrowserLeaseActiveLocked(now) {
		// The Windows acceptance runner leases the browser receiver explicitly.
		// The native shell remains alive and responsive, but its idle heartbeat
		// cannot reserve this one test generation.
		receiverReservation = "browser"
		receiverUpdatedAt = time.Time{}
	}
	if strings.EqualFold(prepared.Mode, "media") && receiverReservation != "tauri" {
		// A browser receiver is relaunched with a new cast ID and presentation
		// generation. Its predecessor's heartbeat must not shorten the new page's
		// startup grace period or make the watchdog immediately relaunch it again.
		receiverUpdatedAt = time.Time{}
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
	a.castReceiverRelaunchAt = time.Time{}
	a.castReceiverUnhealthySince = time.Time{}
	a.castReceiverUnhealthyStatus = ""
	a.castPageCleanupPending = false
	a.castReceiverCleanupPending = false
	a.castSession = CastStatus{
		Active:                true,
		ID:                    sessionID,
		URL:                   prepared.URL,
		Title:                 prepared.Title,
		Source:                prepared.Source,
		Mode:                  prepared.Mode,
		ContentType:           prepared.ContentType,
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
		ContentType:       status.ContentType,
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

func castPagePresentationTransitionPending(status CastStatus) bool {
	if !status.Active || !strings.EqualFold(status.Mode, "page") {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(status.PresentationStatus)) {
	case "preparing", "pending":
		return true
	default:
		return false
	}
}

func (a *App) controlCast(ctx context.Context, req castControlRequest) (CastStatus, error) {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		return CastStatus{}, errors.New("投屏动作不能为空")
	}
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	if action == "queue_next" && strings.TrimSpace(req.ID) == "" {
		a.castMu.RLock()
		active := a.castSession.Active
		a.castMu.RUnlock()
		if active {
			return CastStatus{}, errCastSessionChanged
		}
	}
	if err := a.requireExpectedCastIDLocked(req.ID); err != nil {
		return CastStatus{}, err
	}
	return a.controlCastLocked(ctx, req, action)
}

func (a *App) requireExpectedCastIDLocked(expectedID string) error {
	expectedID = strings.TrimSpace(expectedID)
	if expectedID == "" {
		return nil
	}
	a.castMu.RLock()
	actualID := a.castSession.ID
	a.castMu.RUnlock()
	if actualID != expectedID {
		return errCastSessionChanged
	}
	return nil
}

func (a *App) currentCastSessionExpectation() castSessionExpectation {
	a.castMu.RLock()
	defer a.castMu.RUnlock()
	return castSessionExpectation{
		active: a.castSession.Active,
		id:     a.castSession.ID,
	}
}

func (a *App) requireExpectedCastSessionStateLocked(expected castSessionExpectation) error {
	a.castMu.RLock()
	actualActive := a.castSession.Active
	actualID := a.castSession.ID
	a.castMu.RUnlock()
	if actualActive != expected.active || actualID != expected.id {
		return errCastSessionChanged
	}
	return nil
}

func (a *App) controlCastLocked(ctx context.Context, req castControlRequest, action string) (CastStatus, error) {
	if action == "stop" {
		return a.stopCastLocked("投屏控制"), nil
	}
	if action == "handoff_display" {
		return a.handoffCastToDisplayLocked(ctx, req.TargetID)
	}
	if action == "rebind_page" {
		return a.rebindPageCastTargetLocked(ctx)
	}
	if action == "queue_next" {
		response, err := a.playQueuedCastLocked(ctx, "", "投屏控制")
		if err != nil {
			return CastStatus{}, err
		}
		return response.Cast, nil
	}
	if action == "previous" {
		return a.previousCastLocked(ctx, "投屏控制")
	}
	if action == "open_external" {
		status, err := a.reopenExternalCastTargetLocked(ctx)
		if err != nil {
			return CastStatus{}, err
		}
		a.logEvent("投屏网页外部打开：%s", status.Title)
		a.notifyDLNAEventSubscribers("AVTransport")
		return status, nil
	}
	a.castMu.Lock()
	if !a.castSession.Active {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前没有投屏内容")
	}
	if a.castSession.CleanupPending {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("投屏窗口清理未完成，只能先停止投屏重试清理")
	}
	if strings.EqualFold(a.castSession.Mode, "page") {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("网页投屏未建立与目标窗口的精确播控连接，请切到手机触控板直接操作投屏窗口")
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

	if action == "next_episode" {
		if response, err := a.playQueuedCastLocked(ctx, "", "投屏控制"); err == nil {
			a.logEvent("投屏控制：%s", action)
			return response.Cast, nil
		}
	}
	if action == "prev_episode" {
		previous, err := a.previousCastLocked(ctx, "投屏控制")
		if err == nil {
			a.logEvent("投屏控制：%s", action)
			return previous, nil
		}
		a.logEvent("投屏上一集动作失败：%v", err)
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
	if castPagePresentationTransitionPending(a.castSession) {
		a.castMu.Unlock()
		return CastStatus{}, errCastPagePresentationPending
	}
	if len(a.castBackStack) == 0 {
		if !a.castSession.Active {
			a.castMu.Unlock()
			return CastStatus{}, errors.New("当前没有上一条投屏")
		}
		if strings.EqualFold(a.castSession.Mode, "page") {
			a.castMu.Unlock()
			return CastStatus{}, errors.New("网页投屏没有可切换的上一条记录，请用手机触控板操作投屏窗口")
		}
		a.castSession.CommandSeq++
		a.castSession.Command = "seek"
		a.castSession.CommandValue = 0
		a.castSession.PositionSeconds = 0
		a.castSession.Status = castStatusForAction("seek", a.castSession.Status)
		a.castSession.UpdatedAt = time.Now()
		status := a.castStatusResponseLocked()
		a.castMu.Unlock()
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
		ContentType:       item.ContentType,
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
	if castPagePresentationTransitionPending(status) || (strings.EqualFold(status.Mode, "page") && nativeRestorePending && status.PresentationStatus != "presented") {
		return CastStatus{}, errCastPagePresentationPending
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
	bumpPresentation := true
	presentationStatus := "presented"
	if !strings.EqualFold(status.Mode, "page") && strings.EqualFold(status.ReceiverKind, "browser") {
		// PresentCastReceiver moves and verifies the existing browser window
		// synchronously. Its launch URL still carries the current presentation
		// sequence, so changing that sequence here would invalidate every later
		// heartbeat from the healthy receiver.
		bumpPresentation = false
		if status.PresentationStatus == "pending" || status.PresentationStatus == "preparing" {
			// Moving the process does not prove that the receiver page has loaded
			// the exact cast generation. Keep waiting for that heartbeat.
			presentationStatus = "pending"
		}
	}
	return a.recordCastDisplayTargetValueLocked(display, status.ID, bumpPresentation, presentationStatus)
}

func (a *App) rebindPageCastTargetLocked(ctx context.Context) (CastStatus, error) {
	a.castMu.RLock()
	status := a.castStatusResponseLocked()
	nativeRestorePending := a.castNativeRestorePending
	a.castMu.RUnlock()
	if !status.Active {
		return CastStatus{}, errors.New("当前没有投屏内容")
	}
	if !strings.EqualFold(status.Mode, "page") {
		return CastStatus{}, errors.New("只有网页投屏可以重新绑定输入窗口")
	}
	if status.CleanupPending {
		return CastStatus{}, errors.New("投屏窗口清理未完成，请先停止投屏重试清理")
	}
	if castPagePresentationTransitionPending(status) || (nativeRestorePending && status.PresentationStatus != "presented") {
		return CastStatus{}, errCastPagePresentationPending
	}

	display, err := a.currentCastDisplayTarget(ctx, status)
	if err != nil {
		return CastStatus{}, err
	}
	presenter, ok := a.executor.(control.CastExternalPresenter)
	if !ok {
		err := errors.New("当前平台无法强制呈现网页投屏窗口")
		a.markCastPresentationError(status.ID, err)
		return CastStatus{}, err
	}
	reporter, ok := a.executor.(control.CastExternalInputBindingReporter)
	if !ok {
		err := errors.New("当前平台无法核对网页投屏输入窗口身份")
		a.markCastPresentationError(status.ID, err)
		return CastStatus{}, err
	}

	if err := presenter.PresentCastExternal(context.WithoutCancel(ctx), display.ID); err != nil {
		rebindErr := fmt.Errorf("重新呈现网页投屏窗口失败：%w", err)
		a.markCastPresentationError(status.ID, rebindErr)
		return CastStatus{}, rebindErr
	}
	binding, err := reporter.CurrentCastExternalInputBinding(ctx)
	if err != nil {
		rebindErr := fmt.Errorf("核对网页投屏输入窗口失败：%w", err)
		a.markCastPresentationError(status.ID, rebindErr)
		return CastStatus{}, rebindErr
	}
	if err := validateCastExternalInputBinding(binding, display); err != nil {
		rebindErr := fmt.Errorf("网页投屏输入窗口证据无效：%w", err)
		a.markCastPresentationError(status.ID, rebindErr)
		return CastStatus{}, rebindErr
	}

	now := time.Now()
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if !a.castSession.Active || a.castSession.ID != status.ID || !strings.EqualFold(a.castSession.Mode, "page") {
		return CastStatus{}, errCastSessionChanged
	}
	a.castSession.CommandSeq++
	a.castSession.Command = "rebind_page"
	a.castSession.CommandValue = 0
	a.castSession.ReceiverDisplayID = display.ID
	a.castSession.ReceiverDisplayName = display.Name
	a.castSession.ReceiverDisplayX = display.X
	a.castSession.ReceiverDisplayY = display.Y
	a.castSession.ReceiverDisplayWidth = display.Width
	a.castSession.ReceiverDisplayHeight = display.Height
	a.castSession.Status = "loaded"
	a.markCastPresentationSuccessLocked(now)
	response := a.castStatusResponseLocked()
	response.PageInputBinding = &CastPageInputBinding{
		CastID:                 response.ID,
		PresentationSeq:        response.PresentationSeq,
		ProfilePath:            strings.TrimSpace(binding.ProfilePath),
		ExecutablePath:         strings.TrimSpace(binding.ExecutablePath),
		ProcessID:              binding.ProcessID,
		ProcessCreatedFileTime: binding.ProcessCreatedFileTime,
		WindowHandle:           binding.WindowHandle,
		WindowX:                binding.WindowX,
		WindowY:                binding.WindowY,
		WindowWidth:            binding.WindowWidth,
		WindowHeight:           binding.WindowHeight,
		DisplayID:              display.ID,
		DisplayX:               display.X,
		DisplayY:               display.Y,
		DisplayWidth:           display.Width,
		DisplayHeight:          display.Height,
		BoundAt:                now,
	}
	a.logEvent("网页投屏输入窗口已重新绑定：%s", display.Name)
	return response, nil
}

func (a *App) currentCastDisplayTarget(ctx context.Context, status CastStatus) (castDisplayTarget, error) {
	if target := sanitizeCastTargetID(status.ReceiverDisplayID); target != "" {
		return a.describeCastDisplayTarget(ctx, target)
	}
	displays, displayError := a.displaySnapshot(ctx)
	if displayError != "" {
		return castDisplayTarget{}, fmt.Errorf("读取投屏显示器失败：%s", displayError)
	}
	if len(displays) == 0 {
		return castDisplayTarget{}, errors.New("当前没有可用投屏显示器")
	}
	selected := displays[0]
	for _, display := range displays {
		if display.Primary {
			selected = display
			break
		}
	}
	return castDisplayTargetFromInfo(selected), nil
}

func validateCastExternalInputBinding(binding control.CastExternalInputBinding, display castDisplayTarget) error {
	if strings.TrimSpace(binding.ProfilePath) == "" || strings.TrimSpace(binding.ExecutablePath) == "" {
		return errors.New("专用 profile 或浏览器路径为空")
	}
	if binding.ProcessID == 0 || binding.ProcessCreatedFileTime == 0 || binding.WindowHandle == 0 {
		return errors.New("进程创建标识或窗口句柄不完整")
	}
	if binding.WindowWidth <= 0 || binding.WindowHeight <= 0 || display.Width <= 0 || display.Height <= 0 {
		return errors.New("窗口或显示器尺寸无效")
	}
	windowRight := int64(binding.WindowX) + int64(binding.WindowWidth)
	windowBottom := int64(binding.WindowY) + int64(binding.WindowHeight)
	displayRight := int64(display.X) + int64(display.Width)
	displayBottom := int64(display.Y) + int64(display.Height)
	intersectionWidth := minInt64(windowRight, displayRight) - maxInt64(int64(binding.WindowX), int64(display.X))
	intersectionHeight := minInt64(windowBottom, displayBottom) - maxInt64(int64(binding.WindowY), int64(display.Y))
	if intersectionWidth <= 0 || intersectionHeight <= 0 {
		return errors.New("网页投屏窗口未落在目标显示器上")
	}
	coverage := (float64(intersectionWidth) * float64(intersectionHeight)) /
		(float64(display.Width) * float64(display.Height))
	if coverage < 0.90 {
		return fmt.Errorf("网页投屏窗口仅覆盖目标显示器 %.1f%%，低于 90%%", coverage*100)
	}
	return nil
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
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
	return a.reopenExternalCastTargetLocked(ctx)
}

func (a *App) reopenExternalCastTargetLocked(ctx context.Context) (CastStatus, error) {
	a.castMu.Lock()
	if !a.castSession.Active {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前没有可打开的投屏内容")
	}
	if a.castSession.CleanupPending {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("投屏窗口清理未完成，请先停止投屏重试清理")
	}
	if castPagePresentationTransitionPending(a.castSession) {
		a.castMu.Unlock()
		return CastStatus{}, errCastPagePresentationPending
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
				return a.recordCastCleanupError(status.ID, fmt.Errorf("关闭上一网页投屏窗口失败：%w", err), castCleanupTargetPage)
			}
		}
	}
	if !strings.EqualFold(status.Mode, "page") {
		awaitingNative, err := a.launchCastReceiverIfNeeded(ctx, before, now, status)
		if err != nil {
			if control.IsCastWindowCleanupError(err) {
				return a.recordCastCleanupError(status.ID, err, castCleanupTargetReceiver)
			}
			return a.markCastPresentationError(status.ID, err)
		}
		if awaitingNative {
			return a.markCastPresentationPending(status.ID)
		}
		return a.currentCastStatus()
	}
	if before.ReceiverKind == "browser" {
		if err := a.closeDedicatedCastReceiver("切换到网页投屏"); err != nil {
			return a.recordCastCleanupError(status.ID, fmt.Errorf("关闭上一媒体投屏窗口失败：%w", err), castCleanupTargetReceiver)
		}
	}

	nativeRestoreRequired := a.castNativeRestorePendingFor(status.ID)
	if nativeRestoreRequired {
		// Opening the page before Tauri restores its pre-cast window lets the
		// restored desktop shell steal focus and cover the page. Keep this
		// generation pending; Tauri acknowledges the completed restore, and the
		// receiver handler then opens and verifies the page as the final window.
		a.castMu.Lock()
		if a.castSession.Active && a.castSession.ID == status.ID {
			a.castSession.Command = "restore_native"
			a.castSession.Status = "loading"
			a.markCastPresentationPendingLocked(time.Now())
			status = a.castStatusResponseLocked()
		}
		a.castMu.Unlock()
		return status
	}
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
				a.castPageCleanupPending = true
			}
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
	launchRequired := receiverReservation == "browser" || (receiverReservation != "tauri" && shouldLaunchCastReceiver(before, now))
	launchCtx := context.WithoutCancel(ctx)
	if launchRequired {
		// The service can restart while a dedicated browser receiver survives.
		// Always sweep the exact receiver profile before a new browser generation;
		// in-memory ownership alone cannot prove that the profile is empty.
		if err := a.closeDedicatedCastReceiver("启动媒体投屏会话"); err != nil {
			return false, &control.CastWindowCleanupError{Err: fmt.Errorf("启动媒体投屏前清理旧接收器失败：%w", err)}
		}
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
	// Window creation and foregrounding only prove that the browser process was
	// presented. The receiver page itself must heartbeat with this presentation
	// sequence before the session is observable as successfully presented.
	a.markCastPresentationPending(status.ID)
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
	a.updateCastReceiverUnhealthyStateLocked("error", now)
	if strings.EqualFold(a.castSession.Mode, "media") {
		a.clearCastReceiverMediaEvidenceLocked()
	}
	a.castSession.UpdatedAt = now
}

func (a *App) recordCastCleanupError(sessionID string, cleanupError error, target string) CastStatus {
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
	if target == castCleanupTargetPage {
		a.castPageCleanupPending = true
	}
	if target == castCleanupTargetReceiver {
		a.castReceiverCleanupPending = true
	}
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
	if strings.EqualFold(a.castSession.Mode, "media") {
		a.clearCastReceiverMediaEvidenceLocked()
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
		(strings.EqualFold(a.castSession.ReceiverKind, "tauri") || a.castReceiverReservation == "tauri") {
		a.castNativeRestorePending = true
	}
}

func shouldLaunchCastReceiver(before CastStatus, now time.Time) bool {
	if before.ReceiverKind == "browser" {
		// Browser receiver URLs are bound to a cast ID and presentation
		// generation. A new session must not reuse the old page identity.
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
				a.maintainCastPresentationIfNeeded(context.Background())
				a.recoverCastReceiverIfNeeded(context.Background(), time.Now())
			}
		}
	}()
}

// maintainCastPresentationIfNeeded verifies the already-presented exact HWND
// without changing a healthy window. If Win+D, minimize, a user move, or a
// display-topology change invalidates the presentation, it performs one
// bounded re-presentation and otherwise surfaces an explicit error.
func (a *App) maintainCastPresentationIfNeeded(ctx context.Context) bool {
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	select {
	case <-a.done:
		return false
	default:
	}
	status := a.currentCastStatus()
	if !status.Active || status.CleanupPending || status.PresentationStatus != "presented" ||
		status.ReceiverDisplayID == "" || status.ReceiverDisplayWidth <= 0 || status.ReceiverDisplayHeight <= 0 {
		return false
	}

	verifyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second)
	defer cancel()
	var verifyError error
	var presentError error
	if strings.EqualFold(status.Mode, "page") {
		verifier, verifyOK := a.executor.(control.CastExternalPresentationVerifier)
		presenter, presentOK := a.executor.(control.CastExternalPresenter)
		if !verifyOK || !presentOK {
			return false
		}
		verifyError = verifier.VerifyCastExternalPresentation(verifyCtx, status.ReceiverDisplayID)
		if verifyError == nil {
			return false
		}
		presentError = presenter.PresentCastExternal(verifyCtx, status.ReceiverDisplayID)
	} else if strings.EqualFold(status.ReceiverKind, "browser") {
		verifier, verifyOK := a.executor.(control.CastReceiverPresentationVerifier)
		presenter, presentOK := a.executor.(control.CastReceiverPresenter)
		if !verifyOK || !presentOK {
			return false
		}
		verifyError = verifier.VerifyCastReceiverPresentation(verifyCtx, status.ReceiverDisplayID)
		if verifyError == nil {
			return false
		}
		presentError = presenter.PresentCastReceiver(verifyCtx, status.ReceiverDisplayID)
	} else {
		// Tauri owns and validates its HWND in the desktop-shell monitor.
		return false
	}

	if presentError != nil {
		a.markCastPresentationError(status.ID, fmt.Errorf("投屏窗口失去目标屏呈现（%v），自动恢复失败：%w", verifyError, presentError))
		a.logger.Printf("cast presentation watchdog failed: verify=%v present=%v", verifyError, presentError)
		return false
	}
	a.logEvent("投屏窗口偏离目标屏，已自动恢复：%s", status.Title)
	return true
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
		a.castSession.Status = "loading"
		a.castSession.Error = ""
		a.updateCastReceiverUnhealthyStateLocked("loading", now)
		a.clearCastReceiverMediaEvidenceLocked()
		a.castSession.UpdatedAt = now
		status = a.castStatusResponseLocked()
	}
	a.castMu.Unlock()
	if !ok {
		return false
	}
	if err := a.closeDedicatedCastReceiver("投屏接收页自动恢复"); err != nil {
		a.recordCastCleanupError(status.ID, fmt.Errorf("自动恢复前清理旧媒体投屏窗口失败：%w", err), castCleanupTargetReceiver)
		a.logger.Printf("cast receiver auto-recover cleanup failed: %v", err)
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
	a.markCastPresentationPending(status.ID)
	a.logEvent("投屏接收页掉线，已重新拉起并等待内容心跳：%s", status.Title)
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
	if a.castNativeRestorePending {
		return CastStatus{}, false
	}
	if session.CleanupPending {
		return CastStatus{}, false
	}
	if !a.castReceiverRelaunchAt.IsZero() && now.Sub(a.castReceiverRelaunchAt) < castReceiverRecoverCooldown {
		return CastStatus{}, false
	}
	soundBlocked := strings.EqualFold(session.ReceiverKind, "tauri") && session.ReceiverSoundBlocked != nil && *session.ReceiverSoundBlocked
	unhealthyTimedOut := false
	if !a.castReceiverUnhealthySince.IsZero() {
		age := now.Sub(a.castReceiverUnhealthySince)
		switch a.castReceiverUnhealthyStatus {
		case "error":
			unhealthyTimedOut = age > castReceiverErrorGrace
		case "loading":
			unhealthyTimedOut = age > castReceiverLoadingTimeout
		}
	}
	presentationFailed := session.PresentationStatus == "error"
	if !soundBlocked && !unhealthyTimedOut && !presentationFailed && session.PresentationStatus != "presented" && session.PresentationStatus != "pending" {
		return CastStatus{}, false
	}
	if soundBlocked || unhealthyTimedOut || presentationFailed {
		return a.castStatusResponseLocked(), true
	}
	if session.ReceiverUpdatedAt.IsZero() {
		if session.StartedAt.IsZero() || now.Sub(session.StartedAt) <= castReceiverStartGrace {
			return CastStatus{}, false
		}
	} else if now.Sub(session.ReceiverUpdatedAt) <= castReceiverRecoverAfter {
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
		if status.PresentationSeq > 0 {
			query.Set("caatvPresentationSeq", strconv.Itoa(status.PresentationSeq))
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
	if receiverKind == "tauri" && a.castAcceptanceBrowserLeaseActiveLocked(time.Now()) {
		// Acceptance uses a short-lived local lease instead of suspending the
		// desktop shell. Keep the shell responsive while refusing its heartbeat
		// as receiver ownership for the leased generation.
		return a.castStatusResponseLocked(), false
	}
	if !a.castSession.Active {
		if receiverStatus == "offline" && receiverKind != "" && receiverKind == a.castSession.ReceiverKind {
			a.castSession.ReceiverKind = ""
			a.clearCastReceiverMediaEvidenceLocked()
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
			a.clearCastReceiverMediaEvidenceLocked()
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
	now := time.Now()
	status := receiverStatus
	if status != "" {
		a.castSession.Status = status
		a.updateCastReceiverUnhealthyStateLocked(status, now)
	}
	if receiverKind != "" {
		if a.castSession.ReceiverKind != "" && a.castSession.ReceiverKind != receiverKind {
			a.clearCastReceiverMediaEvidenceLocked()
		}
		a.castSession.ReceiverKind = receiverKind
		a.castReceiverReservation = ""
		if receiverKind == "tauri" && req.PresentationSuccess {
			a.markCastPresentationSuccessLocked(now)
			a.castNativeRestorePending = false
		} else if receiverKind == "browser" &&
			a.castSession.PresentationStatus == "pending" &&
			req.PresentationSeq == a.castSession.PresentationSeq {
			// A browser receiver is presented only after the exact relaunched page
			// reports a heartbeat. Process creation alone is not content readiness.
			a.markCastPresentationSuccessLocked(now)
		}
	}
	if receiverError := strings.TrimSpace(req.Error); req.PresentationError && receiverError != "" {
		a.markCastPresentationErrorLocked(errors.New(receiverError), now)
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
	if req.ClearReceiverMediaEvidence {
		a.clearCastReceiverMediaEvidenceLocked()
	} else if evidence := req.ReceiverMediaEvidence; evidence != nil {
		muted := *evidence.Muted
		volume := *evidence.Volume
		soundBlocked := evidence.SoundBlocked != nil && *evidence.SoundBlocked
		a.castSession.ReceiverPlaybackEngine = sanitizeCastReceiverPlaybackEngine(evidence.PlaybackEngine)
		a.castSession.ReceiverMuted = &muted
		a.castSession.ReceiverVolume = &volume
		a.castSession.ReceiverSoundBlocked = &soundBlocked
	}
	if a.castSession.DurationSeconds > 0 && a.castSession.PositionSeconds > a.castSession.DurationSeconds {
		a.castSession.PositionSeconds = a.castSession.DurationSeconds
	}
	a.castSession.UpdatedAt = now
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
		a.clearCastReceiverMediaEvidenceLocked()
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
			ContentType:       next.ContentType,
			ReceiverDisplayID: next.ReceiverDisplayID,
		}, time.Now(), true)
		a.logEvent("投屏自动下一条：%s -> %s", previousTitle, a.castSession.Title)
	} else if status == "ended" && strings.EqualFold(a.castSession.Mode, "media") {
		a.castSession.Active = false
		a.castSession.CommandSeq++
		a.castSession.Command = "stop"
		a.castSession.ReceiverKind = ""
		a.clearCastReceiverMediaEvidenceLocked()
		a.castSession.ReceiverUpdatedAt = time.Time{}
		a.castReceiverReservation = ""
	}
	return a.castStatusResponseLocked(), castReceiverUpdateShouldNotifyAVTransport(before, a.castSession)
}

func shouldAcceptIdleCastReceiver(_ CastStatus, receiverKind string, _ time.Time) bool {
	return receiverKind == "tauri"
}

func shouldAcceptActiveCastReceiver(currentKind, reservedKind, receiverKind string) bool {
	if receiverKind == "" {
		return false
	}
	if currentKind != "" {
		return currentKind == receiverKind
	}
	if reservedKind != "" {
		return reservedKind == receiverKind
	}
	return receiverKind == "browser"
}

func (a *App) setActiveCastReceiverKind(id, receiverKind string) {
	receiverKind = sanitizeCastReceiverKind(receiverKind)
	if receiverKind == "" {
		return
	}
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if a.castSession.Active && a.castSession.ID == id {
		if a.castSession.ReceiverKind != "" && a.castSession.ReceiverKind != receiverKind {
			a.clearCastReceiverMediaEvidenceLocked()
		}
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
	return a.stopCastLocked(origin)
}

func (a *App) stopCastExpected(origin, expectedID string) (CastStatus, error) {
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	if err := a.requireExpectedCastIDLocked(expectedID); err != nil {
		return CastStatus{}, err
	}
	return a.stopCastLocked(origin), nil
}

func (a *App) stopCastLocked(origin string) CastStatus {
	a.castMu.Lock()
	wasActive := a.castSession.Active
	sessionID := a.castSession.ID
	title := a.castSession.Title
	mode := a.castSession.Mode
	receiverKind := a.castSession.ReceiverKind
	receiverReservation := a.castReceiverReservation
	retryPageCleanup := a.castPageCleanupPending
	retryReceiverCleanup := a.castReceiverCleanupPending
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
	a.clearCastReceiverMediaEvidenceLocked()
	a.castSession.ReceiverDisplayID = ""
	a.castSession.ReceiverDisplayName = ""
	a.castSession.ReceiverDisplayX = 0
	a.castSession.ReceiverDisplayY = 0
	a.castSession.ReceiverDisplayWidth = 0
	a.castSession.ReceiverDisplayHeight = 0
	a.castSession.ReceiverKind = ""
	a.castReceiverReservation = ""
	a.castReceiverUnhealthySince = time.Time{}
	a.castReceiverUnhealthyStatus = ""
	a.castNativeRestorePending = nativeRestorePending
	a.castSession.ReceiverUpdatedAt = time.Time{}
	a.castSession.UpdatedAt = time.Now()
	a.castSession.ReceiverURL = a.primaryURL + "/cast"
	a.castMu.Unlock()
	var cleanupError error
	closePageProfile := (wasActive && strings.EqualFold(mode, "page")) || retryPageCleanup
	closeReceiverProfile := (wasActive && strings.EqualFold(mode, "media") &&
		(strings.EqualFold(receiverKind, "browser") || strings.EqualFold(receiverReservation, "browser"))) || retryReceiverCleanup
	pageCleanupFailed := false
	receiverCleanupFailed := false
	if presenter, ok := a.executor.(control.CastExternalPresenter); ok && closePageProfile {
		if err := presenter.CloseCastExternal(context.Background()); err != nil {
			a.logger.Printf("cast page close failed: %v", err)
			cleanupError = fmt.Errorf("关闭网页投屏窗口失败：%w", err)
			pageCleanupFailed = true
		}
	}
	if closeReceiverProfile {
		if err := a.closeDedicatedCastReceiver("停止投屏"); err != nil {
			receiverCleanupError := fmt.Errorf("关闭媒体投屏窗口失败：%w", err)
			cleanupError = errors.Join(cleanupError, receiverCleanupError)
			receiverCleanupFailed = true
		}
	}
	a.castMu.Lock()
	if a.castSession.ID == sessionID && !a.castSession.Active {
		a.castPageCleanupPending = pageCleanupFailed
		a.castReceiverCleanupPending = receiverCleanupFailed
	}
	a.castMu.Unlock()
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
			clearCastStatusReceiverMediaEvidence(&status)
		}
		return status
	}
	if !status.StartedAt.IsZero() && now.Sub(status.StartedAt) > castReceiverStartGrace {
		status.Status = "error"
		status.Error = firstNonEmpty(status.Error, "投屏接收页未连接")
		clearCastStatusReceiverMediaEvidence(&status)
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
		ContentType:       prepared.ContentType,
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
		ContentType:       prepared.ContentType,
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
	// Queue playback can be entered directly by macros and DLNA, outside the
	// session-aware cast control endpoint. Capture both activity and generation
	// before waiting for the operation lock so those paths cannot replace a cast
	// that started while they were queued.
	expected := a.currentCastSessionExpectation()
	return a.playQueuedCastWithExpectation(ctx, id, origin, expected)
}

func (a *App) playQueuedCastWithExpectation(ctx context.Context, id string, origin string, expected castSessionExpectation) (CastQueuePlayResponse, error) {
	a.castOpMu.Lock()
	defer a.castOpMu.Unlock()
	if err := a.requireExpectedCastSessionStateLocked(expected); err != nil {
		return CastQueuePlayResponse{}, err
	}
	return a.playQueuedCastLocked(ctx, id, origin)
}

func (a *App) playQueuedCastLocked(ctx context.Context, id string, origin string) (CastQueuePlayResponse, error) {
	id = strings.TrimSpace(id)
	a.castMu.Lock()
	if a.castSession.CleanupPending {
		a.castMu.Unlock()
		return CastQueuePlayResponse{}, errors.New("上一次投屏窗口清理未完成，请先停止投屏重试清理")
	}
	if castPagePresentationTransitionPending(a.castSession) {
		a.castMu.Unlock()
		return CastQueuePlayResponse{}, errCastPagePresentationPending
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
		ContentType:       item.ContentType,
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
		ContentType:       status.ContentType,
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
	firstAutomaticTarget := inheritedID == ""
	if inheritedID != "" {
		if display, err := a.describeCastDisplayTarget(ctx, inheritedID); err == nil {
			return display.ID, nil
		} else {
			a.logger.Printf("inherited cast display is stale, falling back to primary: %v", err)
		}
	}
	displays, displayError := a.displaySnapshot(ctx)
	if displayError != "" {
		if firstAutomaticTarget && !strings.EqualFold(a.executor.Name(), "windows") {
			return "", nil
		}
		return "", fmt.Errorf("无法为自动投屏确定主显示器：%s", displayError)
	}
	if len(displays) == 0 {
		if firstAutomaticTarget && !strings.EqualFold(a.executor.Name(), "windows") {
			return "", nil
		}
		return "", errors.New("自动投屏无法找到可用显示器")
	}
	if firstAutomaticTarget && !isWindowsDisplaySnapshot(displays, "") {
		// Non-Windows executors historically allow the receiver itself to choose
		// a display. Windows always exposes stable win-display-v1 IDs and must be
		// resolved here so Tauri and Chromium cannot disagree on "自动".
		return "", nil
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
		return "", errors.New("自动投屏的主显示器缺少稳定标识")
	}
	return fallbackID, nil
}

func (a *App) describeCastDisplayTarget(ctx context.Context, target string) (castDisplayTarget, error) {
	displays, displayError := a.displaySnapshot(ctx)
	if displayError != "" {
		return castDisplayTarget{}, fmt.Errorf("读取投屏显示器失败：%s", displayError)
	}
	if isWindowsDisplaySnapshot(displays, target) {
		display, err := control.ResolveWindowsDisplayTarget(displays, target)
		if err != nil {
			return castDisplayTarget{}, err
		}
		return castDisplayTargetFromInfo(display), nil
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
	if display.Index > 0 && !strings.HasPrefix(strings.ToLower(strings.TrimSpace(display.ID)), "win-display-v1-") {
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

func isWindowsDisplaySnapshot(displays []control.DisplayInfo, target string) bool {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(target)), "win-display-v1-") {
		return true
	}
	for _, display := range displays {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(display.ID)), "win-display-v1-") {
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
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	contentType := normalizeCastContentType(req.ContentType, parsed)
	if mode == "" {
		if isCastProbeMediaContentType(contentType) {
			mode = "media"
		} else {
			mode = inferCastMode(parsed)
		}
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
		ContentType:       contentType,
		ReceiverDisplayID: receiverDisplayID,
	}, nil
}

func normalizeCastContentType(value string, parsed *url.URL) string {
	contentType := normalizeContentType(value)
	switch contentType {
	case "application/x-mpegurl", "audio/mpegurl", "audio/x-mpegurl", "video/mpegurl", "video/x-mpegurl":
		contentType = "application/vnd.apple.mpegurl"
	case "video/vnd.mpeg.dash.mpd":
		contentType = "application/dash+xml"
	}
	ext := ""
	if parsed != nil {
		ext = strings.ToLower(path.Ext(parsed.Path))
	}
	switch ext {
	case ".m3u8":
		return "application/vnd.apple.mpegurl"
	case ".mpd":
		return "application/dash+xml"
	}
	if contentType != "" {
		return contentType
	}
	switch ext {
	case ".mp4", ".m4v":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ogg", ".ogv":
		return "video/ogg"
	case ".mov":
		return "video/quicktime"
	case ".mp3":
		return "audio/mpeg"
	case ".m4a":
		return "audio/mp4"
	case ".aac":
		return "audio/aac"
	case ".wav":
		return "audio/wav"
	case ".flac":
		return "audio/flac"
	default:
		return ""
	}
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

func sanitizeCastReceiverPlaybackEngine(engine string) string {
	switch strings.ToLower(strings.TrimSpace(engine)) {
	case "native", "hls", "dash":
		return strings.ToLower(strings.TrimSpace(engine))
	default:
		return ""
	}
}

func (a *App) clearCastReceiverMediaEvidenceLocked() {
	clearCastStatusReceiverMediaEvidence(&a.castSession)
}

func clearCastStatusReceiverMediaEvidence(status *CastStatus) {
	status.ReceiverPlaybackEngine = ""
	status.ReceiverMuted = nil
	status.ReceiverVolume = nil
	status.ReceiverSoundBlocked = nil
}

func (a *App) updateCastReceiverUnhealthyStateLocked(status string, now time.Time) {
	status = sanitizeCastStatus(status)
	if status != "loading" && status != "error" {
		if status != "" {
			a.castReceiverUnhealthySince = time.Time{}
			a.castReceiverUnhealthyStatus = ""
		}
		return
	}
	if a.castReceiverUnhealthyStatus != status || a.castReceiverUnhealthySince.IsZero() {
		a.castReceiverUnhealthyStatus = status
		a.castReceiverUnhealthySince = now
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
