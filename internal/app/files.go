package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"caatv/internal/control"
)

const maxSharedFileBytes int64 = 128 << 20
const maxSharedFilesPerUpload = 12

type SharedFile struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	RelativePath string    `json:"relativePath,omitempty"`
	Size         int64     `json:"size"`
	ContentType  string    `json:"contentType"`
	UploadedAt   time.Time `json:"uploadedAt"`
	UploadedBy   string    `json:"uploadedBy,omitempty"`
	DownloadURL  string    `json:"downloadUrl"`
	StreamURL    string    `json:"streamUrl,omitempty"`
	Castable     bool      `json:"castable"`
}

type sharedFileCastTitleSync struct {
	Current   bool
	Queue     int
	BackStack int
	History   int
	Favorites int
}

func (s sharedFileCastTitleSync) Total() int {
	total := s.Queue + s.BackStack + s.History + s.Favorites
	if s.Current {
		total++
	}
	return total
}

type sharedFileCastReferenceRemoval struct {
	Current   bool
	Queue     int
	BackStack int
	History   int
	Favorites int
}

type sharedFileArchiveEntry struct {
	File        SharedFile
	Path        string
	ArchiveName string
	Info        os.FileInfo
}

func (r sharedFileCastReferenceRemoval) Total() int {
	total := r.Queue + r.BackStack + r.History + r.Favorites
	if r.Current {
		total++
	}
	return total
}

func (a *App) sharedFilesDir() string {
	return filepath.Join(a.store.DataDir(), "files")
}

func (a *App) saveSharedFile(w http.ResponseWriter, r *http.Request, uploadedBy string) (SharedFile, error) {
	files, err := a.saveSharedFiles(w, r, uploadedBy)
	if err != nil {
		return SharedFile{}, err
	}
	return files[0], nil
}

func (a *App) saveSharedFiles(w http.ResponseWriter, r *http.Request, uploadedBy string) ([]SharedFile, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSharedFileUploadBytes())
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		return nil, errors.New("文件上传格式错误或超过大小限制")
	}
	headers := []*multipart.FileHeader{}
	if r.MultipartForm != nil {
		headers = r.MultipartForm.File["file"]
	}
	if len(headers) == 0 {
		return nil, errors.New("请选择要上传的文件")
	}
	if len(headers) > maxSharedFilesPerUpload {
		return nil, fmt.Errorf("一次最多上传 %d 个文件", maxSharedFilesPerUpload)
	}

	uploaded := make([]SharedFile, 0, len(headers))
	override := sanitizeSharedFileName(r.FormValue("name"))
	relativePaths := []string{}
	if r.MultipartForm != nil {
		relativePaths = append(relativePaths, r.MultipartForm.Value["path"]...)
		relativePaths = append(relativePaths, r.MultipartForm.Value["relativePath"]...)
	}
	for index, header := range headers {
		nameOverride := ""
		if len(headers) == 1 && override != "" && override != "upload.bin" {
			nameOverride = override
		}
		relativePath := ""
		if index < len(relativePaths) {
			relativePath = relativePaths[index]
		}
		file, err := a.saveSharedFileHeader(header, uploadedBy, nameOverride, relativePath)
		if err != nil {
			for _, saved := range uploaded {
				_, _ = a.deleteSharedFile(saved.ID)
			}
			if len(headers) > 1 {
				return nil, fmt.Errorf("第 %d 个文件上传失败：%w", index+1, err)
			}
			return nil, err
		}
		uploaded = append(uploaded, file)
	}
	return uploaded, nil
}

func (a *App) saveSharedFileHeader(header *multipart.FileHeader, uploadedBy, nameOverride, relativePath string) (SharedFile, error) {
	input, err := header.Open()
	if err != nil {
		return SharedFile{}, errors.New("读取上传文件失败")
	}
	defer input.Close()

	name := sanitizeSharedFileName(header.Filename)
	if nameOverride != "" {
		name = nameOverride
	}
	cleanRelativePath := sanitizeSharedFileRelativePath(relativePath, name)
	id := newSharedFileID()
	if err := os.MkdirAll(a.sharedFilesDir(), 0o755); err != nil {
		return SharedFile{}, fmt.Errorf("创建文件目录失败：%w", err)
	}
	dataPath, metaPath, err := a.sharedFilePaths(id)
	if err != nil {
		return SharedFile{}, err
	}
	output, err := os.OpenFile(dataPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return SharedFile{}, fmt.Errorf("保存文件失败：%w", err)
	}
	defer output.Close()

	buffer := make([]byte, 512)
	n, readErr := input.Read(buffer)
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		_ = os.Remove(dataPath)
		return SharedFile{}, errors.New("读取上传文件失败")
	}
	contentType := sharedFileContentType(name, header.Header.Get("Content-Type"), buffer[:n])
	var written int64
	if n > 0 {
		count, err := output.Write(buffer[:n])
		if err != nil {
			_ = os.Remove(dataPath)
			return SharedFile{}, errors.New("保存文件失败")
		}
		written += int64(count)
	}
	remaining := maxSharedFileBytes - written + 1
	count, err := io.Copy(output, io.LimitReader(input, remaining))
	if err != nil {
		_ = os.Remove(dataPath)
		return SharedFile{}, errors.New("保存文件失败")
	}
	written += count
	if written > maxSharedFileBytes {
		_ = os.Remove(dataPath)
		return SharedFile{}, errors.New("文件不能超过 128 MB")
	}
	if written == 0 {
		_ = os.Remove(dataPath)
		return SharedFile{}, errors.New("不能上传空文件")
	}

	file := SharedFile{
		ID:           id,
		Name:         name,
		RelativePath: cleanRelativePath,
		Size:         written,
		ContentType:  contentType,
		UploadedAt:   time.Now().UTC(),
		UploadedBy:   trimRunes(uploadedBy, 36),
		DownloadURL:  sharedFileDownloadURL(id),
	}
	file = hydrateSharedFile(file)
	if err := writeSharedFileMeta(metaPath, file); err != nil {
		_ = os.Remove(dataPath)
		return SharedFile{}, fmt.Errorf("保存文件元数据失败：%w", err)
	}
	return file, nil
}

func maxSharedFileUploadBytes() int64 {
	return (maxSharedFileBytes + (1 << 20)) * int64(maxSharedFilesPerUpload)
}

func (a *App) listSharedFiles() []SharedFile {
	entries, err := os.ReadDir(a.sharedFilesDir())
	if err != nil {
		return []SharedFile{}
	}
	files := []SharedFile{}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		file, dataPath, err := a.sharedFileByID(id)
		if err != nil {
			continue
		}
		if stat, err := os.Stat(dataPath); err == nil {
			file.Size = stat.Size()
		}
		file = hydrateSharedFile(file)
		files = append(files, file)
	}
	slices.SortFunc(files, func(a, b SharedFile) int {
		if !a.UploadedAt.Equal(b.UploadedAt) {
			if a.UploadedAt.After(b.UploadedAt) {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return files
}

func (a *App) sharedFileByID(id string) (SharedFile, string, error) {
	dataPath, metaPath, err := a.sharedFilePaths(id)
	if err != nil {
		return SharedFile{}, "", err
	}
	bytes, err := os.ReadFile(metaPath)
	if err != nil {
		return SharedFile{}, "", errors.New("文件不存在")
	}
	var file SharedFile
	if err := json.Unmarshal(bytes, &file); err != nil {
		return SharedFile{}, "", errors.New("文件元数据损坏")
	}
	if file.ID == "" {
		file.ID = id
	}
	if file.DownloadURL == "" {
		file.DownloadURL = sharedFileDownloadURL(file.ID)
	}
	if file.ContentType == "" {
		file.ContentType = "application/octet-stream"
	}
	if _, err := os.Stat(dataPath); err != nil {
		return SharedFile{}, "", errors.New("文件不存在")
	}
	file = hydrateSharedFile(file)
	return file, dataPath, nil
}

func (a *App) deleteSharedFile(id string) (SharedFile, error) {
	file, dataPath, err := a.sharedFileByID(id)
	if err != nil {
		return SharedFile{}, err
	}
	_, metaPath, err := a.sharedFilePaths(id)
	if err != nil {
		return SharedFile{}, err
	}
	_ = os.Remove(dataPath)
	_ = os.Remove(metaPath)
	return file, nil
}

func (a *App) deleteSharedFiles(ids []string) ([]SharedFile, error) {
	removed := make([]SharedFile, 0, len(ids))
	seen := map[string]bool{}
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		deleted, err := a.deleteSharedFile(id)
		if err != nil {
			if err.Error() == "文件不存在" || err.Error() == "文件 ID 无效" {
				continue
			}
			return removed, err
		}
		removed = append(removed, deleted)
	}
	return removed, nil
}

func (a *App) moveSharedFiles(ids []string, folder string) ([]SharedFile, string, error) {
	cleanFolder := sanitizeSharedFileFolderPath(folder)
	moved := make([]SharedFile, 0, len(ids))
	seen := map[string]bool{}
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		file, _, err := a.sharedFileByID(id)
		if err != nil {
			if err.Error() == "文件不存在" || err.Error() == "文件 ID 无效" {
				continue
			}
			return moved, cleanFolder, err
		}
		_, metaPath, err := a.sharedFilePaths(id)
		if err != nil {
			return moved, cleanFolder, err
		}
		file.RelativePath = sharedFileRelativePathInFolder(cleanFolder, file.Name)
		file = hydrateSharedFile(file)
		if err := writeSharedFileMeta(metaPath, file); err != nil {
			return moved, cleanFolder, fmt.Errorf("保存文件元数据失败：%w", err)
		}
		moved = append(moved, file)
	}
	return moved, cleanFolder, nil
}

func (a *App) sharedFileArchiveEntries(ids []string) ([]sharedFileArchiveEntry, error) {
	entries := make([]sharedFileArchiveEntry, 0, len(ids))
	seenIDs := map[string]bool{}
	seenNames := map[string]int{}
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" || seenIDs[id] {
			continue
		}
		seenIDs[id] = true
		file, dataPath, err := a.sharedFileByID(id)
		if err != nil {
			if err.Error() == "文件不存在" || err.Error() == "文件 ID 无效" {
				continue
			}
			return entries, err
		}
		info, err := os.Stat(dataPath)
		if err != nil {
			continue
		}
		archiveName := uniqueSharedArchiveName(file, seenNames)
		entries = append(entries, sharedFileArchiveEntry{
			File:        file,
			Path:        dataPath,
			ArchiveName: archiveName,
			Info:        info,
		})
	}
	return entries, nil
}

func (a *App) clearSharedFiles() ([]SharedFile, error) {
	files := a.listSharedFiles()
	removed := make([]SharedFile, 0, len(files))
	for _, file := range files {
		deleted, err := a.deleteSharedFile(file.ID)
		if err != nil {
			if err.Error() == "文件不存在" {
				continue
			}
			return removed, err
		}
		removed = append(removed, deleted)
	}
	return removed, nil
}

func uniqueSharedArchiveName(file SharedFile, seen map[string]int) string {
	name := sanitizeSharedArchivePath(file.RelativePath, file.Name)
	if name == "" {
		name = sanitizeSharedFileName(file.Name)
	}
	if name == "" {
		name = "upload.bin"
	}
	count := seen[name]
	seen[name] = count + 1
	if count == 0 {
		return name
	}
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	next := fmt.Sprintf("%s (%d)%s", base, count+1, ext)
	for seen[next] > 0 {
		count++
		next = fmt.Sprintf("%s (%d)%s", base, count+1, ext)
	}
	seen[next] = 1
	return next
}

func (a *App) renameSharedFile(id string, name string) (SharedFile, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return SharedFile{}, "", errors.New("文件名不能为空")
	}
	cleanName := sanitizeSharedFileName(name)
	file, _, err := a.sharedFileByID(id)
	if err != nil {
		return SharedFile{}, "", err
	}
	_, metaPath, err := a.sharedFilePaths(id)
	if err != nil {
		return SharedFile{}, "", err
	}
	oldName := file.Name
	file.Name = cleanName
	if mediaType := mediaContentTypeByExtension(cleanName); mediaType != "" {
		file.ContentType = mediaType
	}
	file = hydrateSharedFile(file)
	if err := writeSharedFileMeta(metaPath, file); err != nil {
		return SharedFile{}, "", fmt.Errorf("保存文件元数据失败：%w", err)
	}
	return file, oldName, nil
}

func (a *App) syncSharedFileCastTitles(file SharedFile) (sharedFileCastTitleSync, error) {
	summary := sharedFileCastTitleSync{}
	if file.ID == "" || strings.TrimSpace(file.Name) == "" {
		return summary, nil
	}
	name := strings.TrimSpace(file.Name)
	notifyAVTransport := false

	a.castMu.Lock()
	if castFavoriteURLMatchesSharedFile(a.castSession.URL, file.ID) && a.castSession.Title != name {
		a.castSession.Title = name
		a.castSession.UpdatedAt = time.Now()
		summary.Current = true
		notifyAVTransport = true
	}
	for index := range a.castQueue {
		if !castFavoriteURLMatchesSharedFile(a.castQueue[index].URL, file.ID) || a.castQueue[index].Title == name {
			continue
		}
		oldTitle := a.castQueue[index].Title
		a.castQueue[index].Title = name
		if a.castQueueLastChange != nil && a.castQueueLastChange.ItemTitle == oldTitle {
			a.castQueueLastChange.ItemTitle = name
		}
		summary.Queue++
	}
	if a.castQueueUndo != nil {
		for index := range a.castQueueUndo.Items {
			if castFavoriteURLMatchesSharedFile(a.castQueueUndo.Items[index].URL, file.ID) {
				a.castQueueUndo.Items[index].Title = name
			}
		}
	}
	for index := range a.castBackStack {
		if !castFavoriteURLMatchesSharedFile(a.castBackStack[index].URL, file.ID) || a.castBackStack[index].Title == name {
			continue
		}
		a.castBackStack[index].Title = name
		summary.BackStack++
	}
	if summary.Queue > 0 {
		a.persistCastQueueLocked()
	}
	a.castMu.Unlock()

	for _, history := range a.store.CastHistory() {
		if !castFavoriteURLMatchesSharedFile(history.URL, file.ID) || history.Title == name {
			continue
		}
		target := firstNonEmpty(history.ID, history.URL)
		if _, err := a.store.UpdateCastHistoryTitle(target, name); err != nil {
			return summary, err
		}
		summary.History++
	}
	for _, favorite := range a.store.CastFavorites() {
		if !castFavoriteURLMatchesSharedFile(favorite.URL, file.ID) || favorite.Title == name {
			continue
		}
		target := firstNonEmpty(favorite.ID, favorite.URL)
		if _, err := a.store.UpdateCastFavoriteTitle(target, name); err != nil {
			return summary, err
		}
		summary.Favorites++
	}
	if notifyAVTransport {
		a.notifyDLNAEventSubscribers("AVTransport")
	}
	return summary, nil
}

func (a *App) removeSharedFileCastReferences(fileID string) (sharedFileCastReferenceRemoval, error) {
	summary := sharedFileCastReferenceRemoval{}
	fileID = strings.TrimSpace(fileID)
	if fileID == "" {
		return summary, nil
	}
	notifyAVTransport := false
	now := time.Now()
	stoppedSessionID := ""
	stoppedMode := ""
	stoppedReceiverKind := ""
	stoppedReceiverReservation := ""
	stoppedWasActive := false
	retryPageCleanup := false
	retryReceiverCleanup := false
	closePageProfile := false
	closeReceiverProfile := false

	a.castOpMu.Lock()
	a.castMu.Lock()
	if castFavoriteURLMatchesSharedFile(a.castSession.URL, fileID) {
		a.markNativeCastRestorePendingLocked()
		stoppedSessionID = a.castSession.ID
		stoppedMode = a.castSession.Mode
		stoppedReceiverKind = a.castSession.ReceiverKind
		stoppedReceiverReservation = a.castReceiverReservation
		stoppedWasActive = a.castSession.Active
		retryPageCleanup = a.castPageCleanupPending
		retryReceiverCleanup = a.castReceiverCleanupPending
		closePageProfile = retryPageCleanup || (stoppedWasActive && strings.EqualFold(stoppedMode, "page"))
		closeReceiverProfile = retryReceiverCleanup || (stoppedWasActive && strings.EqualFold(stoppedMode, "media") &&
			(strings.EqualFold(stoppedReceiverKind, "browser") || strings.EqualFold(stoppedReceiverReservation, "browser")))
		a.castSession.Active = false
		a.castSession.URL = ""
		a.castSession.Title = ""
		a.castSession.Source = ""
		a.castSession.Mode = ""
		a.castSession.Status = "stopped"
		a.castSession.Error = "源文件已删除"
		a.castSession.PositionSeconds = 0
		a.castSession.DurationSeconds = 0
		a.castSession.PlaybackRate = 0
		a.castSession.AudioDeviceID = ""
		a.castSession.AudioDeviceName = ""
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
		a.castSession.ReceiverUpdatedAt = time.Time{}
		a.castSession.PresentationStatus = "stopped"
		a.castSession.PresentationError = ""
		a.castSession.PresentationUpdatedAt = now
		a.castPageCleanupPending = closePageProfile
		a.castReceiverCleanupPending = closeReceiverProfile
		a.castSession.CleanupPending = closePageProfile || closeReceiverProfile
		a.castSession.UpdatedAt = now
		a.castSession.Command = "stop"
		a.castSession.CommandSeq++
		summary.Current = true
		notifyAVTransport = true
	}
	beforeQueue := cloneCastQueue(a.castQueue)
	a.castQueue, summary.Queue = removeSharedFileCastQueueItems(a.castQueue, fileID)
	if summary.Queue > 0 {
		a.recordCastQueueChangeLocked(beforeQueue, "电脑", "清理失效内容", fmt.Sprintf("%d 条内容", summary.Queue), false)
	}
	a.castBackStack, summary.BackStack = removeSharedFileCastQueueItems(a.castBackStack, fileID)
	a.castMu.Unlock()
	if summary.Current {
		var cleanupError error
		pageCleanupFailed := false
		receiverCleanupFailed := false
		if closePageProfile {
			if presenter, ok := a.executor.(control.CastExternalPresenter); ok {
				if err := presenter.CloseCastExternal(context.Background()); err != nil {
					pageCleanupFailed = true
					cleanupError = errors.Join(cleanupError, fmt.Errorf("删除文件后清理网页投屏窗口失败：%w", err))
					a.logger.Printf("cast page cleanup after file deletion failed: %v", err)
				}
			} else if retryPageCleanup {
				pageCleanupFailed = true
				cleanupError = errors.Join(cleanupError, errors.New("删除文件后无法重试网页投屏窗口清理"))
			}
		}
		if closeReceiverProfile {
			if err := a.closeDedicatedCastReceiver("删除当前投屏文件"); err != nil {
				receiverCleanupFailed = true
				cleanupError = errors.Join(cleanupError, fmt.Errorf("删除文件后清理媒体投屏窗口失败：%w", err))
			}
		}
		a.castMu.Lock()
		if a.castSession.ID == stoppedSessionID && !a.castSession.Active {
			a.castPageCleanupPending = pageCleanupFailed
			a.castReceiverCleanupPending = receiverCleanupFailed
			a.castSession.CleanupPending = pageCleanupFailed || receiverCleanupFailed
			if cleanupError != nil {
				message := cleanupError.Error()
				a.castSession.Status = "error"
				a.castSession.Error = message
				a.castSession.PresentationStatus = "error"
				a.castSession.PresentationError = message
				a.castSession.PresentationUpdatedAt = time.Now()
				a.castSession.UpdatedAt = a.castSession.PresentationUpdatedAt
			}
		}
		a.castMu.Unlock()
	}
	a.castOpMu.Unlock()

	for _, history := range a.store.CastHistory() {
		if !castFavoriteURLMatchesSharedFile(history.URL, fileID) {
			continue
		}
		target := firstNonEmpty(history.ID, history.URL)
		if _, err := a.store.RemoveCastHistory(target); err != nil {
			return summary, err
		}
		summary.History++
	}
	for _, favorite := range a.store.CastFavorites() {
		if !castFavoriteURLMatchesSharedFile(favorite.URL, fileID) {
			continue
		}
		target := firstNonEmpty(favorite.ID, favorite.URL)
		if _, err := a.store.RemoveCastFavorite(target); err != nil {
			return summary, err
		}
		summary.Favorites++
	}
	if notifyAVTransport {
		a.notifyDLNAEventSubscribers("AVTransport")
	}
	return summary, nil
}

func removeSharedFileCastQueueItems(items []CastQueueItem, fileID string) ([]CastQueueItem, int) {
	if len(items) == 0 {
		return items, 0
	}
	filtered := items[:0]
	removed := 0
	for _, item := range items {
		if castFavoriteURLMatchesSharedFile(item.URL, fileID) {
			removed++
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered, removed
}

func castFavoriteURLMatchesSharedFile(rawURL string, fileID string) bool {
	fileID = strings.TrimSpace(fileID)
	if fileID == "" {
		return false
	}
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	return parsed.Path == "/api/files/media" && parsed.Query().Get("id") == fileID
}

func (a *App) sharedFilePaths(id string) (string, string, error) {
	cleanID := sanitizeID(id)
	if cleanID == "" || cleanID != id {
		return "", "", errors.New("文件 ID 无效")
	}
	return filepath.Join(a.sharedFilesDir(), cleanID+".data"), filepath.Join(a.sharedFilesDir(), cleanID+".json"), nil
}

func writeSharedFileMeta(path string, file SharedFile) error {
	bytes, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, bytes, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func sanitizeSharedFileName(value string) string {
	value = strings.TrimSpace(path.Base(strings.ReplaceAll(value, "\\", "/")))
	if value == "." || value == "/" || value == "" {
		return "upload.bin"
	}
	var builder strings.Builder
	for _, char := range value {
		if char < 32 || char == 127 || char == '/' || char == '\\' {
			continue
		}
		builder.WriteRune(char)
	}
	out := strings.TrimSpace(builder.String())
	if out == "" {
		return "upload.bin"
	}
	return trimRunes(out, 120)
}

func sanitizeSharedFileRelativePath(value string, fileName string) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return ""
	}
	parts := strings.Split(value, "/")
	cleanParts := make([]string, 0, len(parts))
	for _, part := range parts {
		clean := sanitizeSharedFilePathSegment(part)
		if clean == "" || clean == "." || clean == ".." {
			continue
		}
		cleanParts = append(cleanParts, clean)
	}
	if len(cleanParts) == 0 {
		return ""
	}
	cleanName := sanitizeSharedFileName(fileName)
	if cleanName == "" || cleanName == "upload.bin" {
		cleanName = cleanParts[len(cleanParts)-1]
	}
	cleanParts[len(cleanParts)-1] = cleanName
	if len(cleanParts) <= 1 {
		return ""
	}
	joined := strings.Join(cleanParts, "/")
	return trimRunes(joined, 240)
}

func sanitizeSharedFileFolderPath(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return ""
	}
	parts := strings.Split(value, "/")
	cleanParts := make([]string, 0, len(parts))
	for _, part := range parts {
		clean := sanitizeSharedFilePathSegment(part)
		if clean == "" || clean == "." || clean == ".." {
			continue
		}
		cleanParts = append(cleanParts, clean)
	}
	if len(cleanParts) == 0 {
		return ""
	}
	return trimRunes(strings.Join(cleanParts, "/"), 200)
}

func sharedFileRelativePathInFolder(folder string, fileName string) string {
	folder = sanitizeSharedFileFolderPath(folder)
	if folder == "" {
		return ""
	}
	return sanitizeSharedFileRelativePath(folder+"/"+sanitizeSharedFileName(fileName), fileName)
}

func sanitizeSharedArchivePath(relativePath string, fileName string) string {
	relativePath = sanitizeSharedFileRelativePath(relativePath, fileName)
	if relativePath == "" {
		return sanitizeSharedFileName(fileName)
	}
	return relativePath
}

func sanitizeSharedFilePathSegment(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	var builder strings.Builder
	for _, char := range value {
		if char < 32 || char == 127 || char == '/' || char == '\\' || char == ':' {
			continue
		}
		builder.WriteRune(char)
	}
	out := strings.TrimSpace(builder.String())
	if out == "" {
		return ""
	}
	return trimRunes(out, 80)
}

func newSharedFileID() string {
	buffer := make([]byte, 6)
	if _, err := rand.Read(buffer); err != nil {
		return fmt.Sprintf("file-%d", time.Now().UnixNano())
	}
	return "file-" + time.Now().UTC().Format("20060102T150405") + "-" + hex.EncodeToString(buffer)
}

func sharedFileDownloadURL(id string) string {
	return "/api/files/download?id=" + id
}

func sharedFileStreamURL(id string) string {
	return "/api/files/media?id=" + id
}

func hydrateSharedFile(file SharedFile) SharedFile {
	if file.ID != "" {
		file.DownloadURL = sharedFileDownloadURL(file.ID)
		file.StreamURL = sharedFileStreamURL(file.ID)
	}
	if file.ContentType == "" {
		file.ContentType = "application/octet-stream"
	}
	file.RelativePath = sanitizeSharedFileRelativePath(file.RelativePath, file.Name)
	if byExt := mediaContentTypeByExtension(file.Name); byExt != "" && !isMediaContentType(file.ContentType) {
		file.ContentType = byExt
	}
	file.Castable = isCastableSharedFile(file)
	return file
}

func sharedFileContentType(name, headerValue string, sample []byte) string {
	value := strings.TrimSpace(headerValue)
	if byExt := mediaContentTypeByExtension(name); byExt != "" && (value == "" || value == "application/octet-stream" || !isMediaContentType(value)) {
		return byExt
	}
	if value != "" && value != "application/octet-stream" {
		return value
	}
	detected := http.DetectContentType(sample)
	if detected != "" {
		return detected
	}
	return "application/octet-stream"
}

func isCastableSharedFile(file SharedFile) bool {
	if isMediaContentType(file.ContentType) {
		return true
	}
	return mediaContentTypeByExtension(file.Name) != ""
}

func isMediaContentType(value string) bool {
	contentType := strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(contentType, "video/") || strings.HasPrefix(contentType, "audio/")
}

func mediaContentTypeByExtension(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if ext == "" {
		return ""
	}
	switch ext {
	case ".mp4":
		return "video/mp4"
	case ".m4v":
		return "video/x-m4v"
	case ".mov":
		return "video/quicktime"
	case ".webm":
		return "video/webm"
	case ".ogv", ".ogg":
		return "video/ogg"
	case ".mkv":
		return "video/x-matroska"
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
	}
	if byExt := mime.TypeByExtension(ext); strings.HasPrefix(byExt, "video/") || strings.HasPrefix(byExt, "audio/") {
		return byExt
	}
	return ""
}

func contentDispositionAttachment(name string) string {
	escaped := strings.NewReplacer("\\", "\\\\", `"`, `\"`).Replace(sanitizeSharedFileName(name))
	return fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, escaped, pathEscapeUTF8(name))
}

func pathEscapeUTF8(value string) string {
	return url.PathEscape(sanitizeSharedFileName(value))
}
