package app

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"caatv/internal/store"
)

func TestFileUploadListDownloadAndDelete(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "clip.txt", "hello caatv")
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", upload.Code, upload.Body.String())
	}
	var file SharedFile
	decodeCastTestJSON(t, upload.Body, &file)
	if file.ID == "" || file.Name != "clip.txt" || file.Size != int64(len("hello caatv")) || file.DownloadURL == "" {
		t.Fatalf("unexpected uploaded file: %+v", file)
	}

	list := doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed struct {
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, list.Body, &listed)
	if len(listed.Files) != 1 || listed.Files[0].ID != file.ID {
		t.Fatalf("unexpected file list: %+v", listed.Files)
	}

	host := doJSONTestRequest(t, handler, http.MethodGet, "/api/host", "", nil)
	if host.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", host.Code, host.Body.String())
	}
	var hostInfo hostResponse
	decodeCastTestJSON(t, host.Body, &hostInfo)
	if len(hostInfo.Files) != 1 || hostInfo.Files[0].ID != file.ID {
		t.Fatalf("host response missing uploaded file: %+v", hostInfo.Files)
	}

	download := doFileDownloadRequest(t, handler, file.ID, device.Token)
	if download.Code != http.StatusOK {
		t.Fatalf("download status=%d body=%s", download.Code, download.Body.String())
	}
	if download.Body.String() != "hello caatv" {
		t.Fatalf("unexpected download body: %q", download.Body.String())
	}
	if disposition := download.Header().Get("Content-Disposition"); !strings.Contains(disposition, "clip.txt") {
		t.Fatalf("missing content disposition filename: %s", disposition)
	}

	remove := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/delete", device.Token, map[string]any{
		"id": file.ID,
	})
	if remove.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", remove.Code, remove.Body.String())
	}
	afterDelete := doFileDownloadRequest(t, handler, file.ID, device.Token)
	if afterDelete.Code != http.StatusNotFound {
		t.Fatalf("expected deleted file to 404, got status=%d body=%s", afterDelete.Code, afterDelete.Body.String())
	}
}

func TestFileUploadPreservesRelativePath(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doMultipartFileRequestWithFields(t, handler, "/api/files", device.Token, "trailer.mp4", "fake mp4 bytes", map[string]string{
		"path": "../Movies/2026/trailer.mp4",
	})
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", upload.Code, upload.Body.String())
	}
	var file SharedFile
	decodeCastTestJSON(t, upload.Body, &file)
	if file.Name != "trailer.mp4" || file.RelativePath != "Movies/2026/trailer.mp4" {
		t.Fatalf("relative path was not preserved safely: %+v", file)
	}

	list := doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed struct {
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, list.Body, &listed)
	if len(listed.Files) != 1 || listed.Files[0].RelativePath != "Movies/2026/trailer.mp4" {
		t.Fatalf("list did not include relative path: %+v", listed.Files)
	}

	rename := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/rename", device.Token, map[string]any{
		"id":   file.ID,
		"name": "trailer-final.mp4",
	})
	if rename.Code != http.StatusOK {
		t.Fatalf("rename status=%d body=%s", rename.Code, rename.Body.String())
	}
	var renamed SharedFile
	decodeCastTestJSON(t, rename.Body, &renamed)
	if renamed.RelativePath != "Movies/2026/trailer-final.mp4" {
		t.Fatalf("rename should preserve folder path and update leaf name: %+v", renamed)
	}
}

func TestFileBatchUploadReturnsFilesAndPreservesRelativePaths(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doMultipartFilesRequest(t, handler, "/api/files/batch", device.Token, []multipartTestFile{
		{filename: "trailer.mp4", content: "fake mp4 bytes", path: "Movies/2026/trailer.mp4"},
		{filename: "notes.txt", content: "notes", path: "../Docs:Raw/notes.txt"},
	})
	if upload.Code != http.StatusCreated {
		t.Fatalf("batch upload status=%d body=%s", upload.Code, upload.Body.String())
	}
	var result struct {
		Count int          `json:"count"`
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, upload.Body, &result)
	if result.Count != 2 || len(result.Files) != 2 {
		t.Fatalf("unexpected batch upload response: %+v", result)
	}
	paths := map[string]string{}
	for _, file := range result.Files {
		paths[file.Name] = file.RelativePath
	}
	if paths["trailer.mp4"] != "Movies/2026/trailer.mp4" || paths["notes.txt"] != "DocsRaw/notes.txt" {
		t.Fatalf("batch upload did not preserve sanitized relative paths: %+v", paths)
	}

	list := doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed struct {
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, list.Body, &listed)
	if len(listed.Files) != 2 {
		t.Fatalf("expected two files after batch upload: %+v", listed.Files)
	}
}

func TestFileDownloadBatchArchivesSelectedFilesWithRelativePaths(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	nestedUpload := doMultipartFileRequestWithFields(t, handler, "/api/files", device.Token, "trailer.mp4", "fake mp4 bytes", map[string]string{
		"path": "Movies/2026/trailer.mp4",
	})
	if nestedUpload.Code != http.StatusCreated {
		t.Fatalf("nested upload status=%d body=%s", nestedUpload.Code, nestedUpload.Body.String())
	}
	rootUpload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "notes.txt", "notes")
	if rootUpload.Code != http.StatusCreated {
		t.Fatalf("root upload status=%d body=%s", rootUpload.Code, rootUpload.Body.String())
	}
	var nested SharedFile
	var root SharedFile
	decodeCastTestJSON(t, nestedUpload.Body, &nested)
	decodeCastTestJSON(t, rootUpload.Body, &root)

	download := doFileDownloadBatchRequest(t, handler, []string{nested.ID, root.ID}, device.Token)
	if download.Code != http.StatusOK {
		t.Fatalf("batch download status=%d body=%s", download.Code, download.Body.String())
	}
	if contentType := download.Header().Get("Content-Type"); !strings.Contains(contentType, "application/zip") {
		t.Fatalf("unexpected content type: %s", contentType)
	}
	if disposition := download.Header().Get("Content-Disposition"); !strings.Contains(disposition, "caatv-files.zip") {
		t.Fatalf("missing zip filename: %s", disposition)
	}
	entries := readZipEntries(t, download.Body.Bytes())
	if entries["Movies/2026/trailer.mp4"] != "fake mp4 bytes" {
		t.Fatalf("missing nested file in archive: %+v", entries)
	}
	if entries["notes.txt"] != "notes" {
		t.Fatalf("missing root file in archive: %+v", entries)
	}
}

func TestFileMoveBatchUpdatesRelativePathAndArchive(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	nestedUpload := doMultipartFileRequestWithFields(t, handler, "/api/files", device.Token, "trailer.mp4", "fake mp4 bytes", map[string]string{
		"path": "Movies/2026/trailer.mp4",
	})
	if nestedUpload.Code != http.StatusCreated {
		t.Fatalf("nested upload status=%d body=%s", nestedUpload.Code, nestedUpload.Body.String())
	}
	rootUpload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "notes.txt", "notes")
	if rootUpload.Code != http.StatusCreated {
		t.Fatalf("root upload status=%d body=%s", rootUpload.Code, rootUpload.Body.String())
	}
	var nested SharedFile
	var root SharedFile
	decodeCastTestJSON(t, nestedUpload.Body, &nested)
	decodeCastTestJSON(t, rootUpload.Body, &root)

	move := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/move-batch", device.Token, map[string]any{
		"ids":    []string{nested.ID, root.ID},
		"folder": "../Archive/May:Cut",
	})
	if move.Code != http.StatusOK {
		t.Fatalf("move status=%d body=%s", move.Code, move.Body.String())
	}
	var moved struct {
		Count  int          `json:"count"`
		Folder string       `json:"folder"`
		Files  []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, move.Body, &moved)
	if moved.Count != 2 || moved.Folder != "Archive/MayCut" || len(moved.Files) != 2 {
		t.Fatalf("unexpected move response: %+v", moved)
	}

	list := doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed struct {
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, list.Body, &listed)
	paths := map[string]string{}
	for _, file := range listed.Files {
		paths[file.Name] = file.RelativePath
	}
	if paths["trailer.mp4"] != "Archive/MayCut/trailer.mp4" || paths["notes.txt"] != "Archive/MayCut/notes.txt" {
		t.Fatalf("files not moved into sanitized folder: %+v", paths)
	}

	download := doFileDownloadBatchRequest(t, handler, []string{nested.ID, root.ID}, device.Token)
	if download.Code != http.StatusOK {
		t.Fatalf("batch download status=%d body=%s", download.Code, download.Body.String())
	}
	entries := readZipEntries(t, download.Body.Bytes())
	if entries["Archive/MayCut/trailer.mp4"] != "fake mp4 bytes" || entries["Archive/MayCut/notes.txt"] != "notes" {
		t.Fatalf("archive did not use moved relative paths: %+v", entries)
	}

	moveRoot := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/move-batch", device.Token, map[string]any{
		"ids":    []string{nested.ID},
		"folder": "",
	})
	if moveRoot.Code != http.StatusOK {
		t.Fatalf("move root status=%d body=%s", moveRoot.Code, moveRoot.Body.String())
	}
	var rootMoved struct {
		Count int          `json:"count"`
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, moveRoot.Body, &rootMoved)
	if rootMoved.Count != 1 || len(rootMoved.Files) != 1 || rootMoved.Files[0].RelativePath != "" {
		t.Fatalf("unexpected root move response: %+v", rootMoved)
	}
	list = doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	listed = struct {
		Files []SharedFile `json:"files"`
	}{}
	decodeCastTestJSON(t, list.Body, &listed)
	for _, file := range listed.Files {
		if file.ID == nested.ID && file.RelativePath != "" {
			t.Fatalf("root move should clear relative path: %+v", file)
		}
	}
}

func TestFileUploadRequiresPairing(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()

	upload := doMultipartFileRequest(t, handler, "/api/files", "", "clip.txt", "hello caatv")
	if upload.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got status=%d body=%s", upload.Code, upload.Body.String())
	}
}

func TestFileUploadExposesCastableMediaStream(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "movie.mp4", "fake mp4 bytes")
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", upload.Code, upload.Body.String())
	}
	var file SharedFile
	decodeCastTestJSON(t, upload.Body, &file)
	if !file.Castable || file.StreamURL == "" {
		t.Fatalf("expected castable media file with stream URL: %+v", file)
	}

	media := doFileMediaRequest(t, handler, file.ID, device.Token)
	if media.Code != http.StatusOK {
		t.Fatalf("media status=%d body=%s", media.Code, media.Body.String())
	}
	if media.Body.String() != "fake mp4 bytes" {
		t.Fatalf("unexpected media body: %q", media.Body.String())
	}
	if contentType := media.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "video/mp4") {
		t.Fatalf("expected video/mp4 content type, got %s", contentType)
	}
	if disposition := media.Header().Get("Content-Disposition"); strings.Contains(strings.ToLower(disposition), "attachment") {
		t.Fatalf("media endpoint should not force attachment: %s", disposition)
	}
}

func TestFileRenameUpdatesMetadataDownloadAndFavorite(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "movie.mp4", "fake mp4 bytes")
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", upload.Code, upload.Body.String())
	}
	var file SharedFile
	decodeCastTestJSON(t, upload.Body, &file)
	if file.StreamURL == "" {
		t.Fatalf("expected stream URL: %+v", file)
	}
	mediaURL := application.primaryURL + file.StreamURL

	save := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/save", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  "Old Movie",
		"source": "手机文件",
		"mode":   "media",
	})
	if save.Code != http.StatusOK {
		t.Fatalf("save favorite status=%d body=%s", save.Code, save.Body.String())
	}
	queue := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/queue", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  "Queued Old Movie",
		"source": "手机文件",
		"mode":   "media",
	})
	if queue.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queue.Code, queue.Body.String())
	}
	start := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/start", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  "Playing Old Movie",
		"source": "手机文件",
		"mode":   "media",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start cast status=%d body=%s", start.Code, start.Body.String())
	}

	rename := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/rename", device.Token, map[string]any{
		"id":   file.ID,
		"name": "../living-room.mov",
	})
	if rename.Code != http.StatusOK {
		t.Fatalf("rename status=%d body=%s", rename.Code, rename.Body.String())
	}
	var renamed SharedFile
	decodeCastTestJSON(t, rename.Body, &renamed)
	if renamed.ID != file.ID || renamed.Name != "living-room.mov" || !renamed.Castable || !strings.HasPrefix(renamed.ContentType, "video/quicktime") {
		t.Fatalf("unexpected renamed file: %+v", renamed)
	}

	list := doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed struct {
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, list.Body, &listed)
	if len(listed.Files) != 1 || listed.Files[0].Name != "living-room.mov" {
		t.Fatalf("list did not reflect rename: %+v", listed.Files)
	}

	download := doFileDownloadRequest(t, handler, file.ID, device.Token)
	if download.Code != http.StatusOK {
		t.Fatalf("download status=%d body=%s", download.Code, download.Body.String())
	}
	if download.Body.String() != "fake mp4 bytes" {
		t.Fatalf("unexpected download body: %q", download.Body.String())
	}
	if disposition := download.Header().Get("Content-Disposition"); !strings.Contains(disposition, "living-room.mov") {
		t.Fatalf("missing renamed content disposition filename: %s", disposition)
	}
	if favorites := application.store.CastFavorites(); len(favorites) != 1 || favorites[0].Title != "living-room.mov" {
		t.Fatalf("favorite title should follow renamed file: %+v", favorites)
	}
	if history := application.store.CastHistory(); len(history) != 1 || history[0].Title != "living-room.mov" {
		t.Fatalf("history title should follow renamed file: %+v", history)
	}
	if status := application.currentCastStatus(); status.Title != "living-room.mov" {
		t.Fatalf("active cast title should follow renamed file: %+v", status)
	}
	if queue := application.currentCastQueue(); len(queue.Items) != 1 || queue.Items[0].Title != "living-room.mov" {
		t.Fatalf("queue title should follow renamed file: %+v", queue)
	}

	blank := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/rename", device.Token, map[string]any{
		"id":   file.ID,
		"name": "   ",
	})
	if blank.Code != http.StatusBadRequest {
		t.Fatalf("blank rename status=%d body=%s", blank.Code, blank.Body.String())
	}
}

func TestFileDeleteRemovesLocalMediaCastReferences(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "movie.mp4", "fake mp4 bytes")
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", upload.Code, upload.Body.String())
	}
	var file SharedFile
	decodeCastTestJSON(t, upload.Body, &file)
	if file.StreamURL == "" {
		t.Fatalf("expected stream URL: %+v", file)
	}
	mediaURL := application.primaryURL + file.StreamURL

	save := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/save", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  file.Name,
		"source": "手机文件",
		"mode":   "media",
	})
	if save.Code != http.StatusOK {
		t.Fatalf("save favorite status=%d body=%s", save.Code, save.Body.String())
	}
	saveExternal := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/save", device.Token, map[string]any{
		"url":   "https://example.com/keep.mp4",
		"title": "Keep",
		"mode":  "media",
	})
	if saveExternal.Code != http.StatusOK {
		t.Fatalf("save external favorite status=%d body=%s", saveExternal.Code, saveExternal.Body.String())
	}
	queue := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/queue", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  file.Name,
		"source": "手机文件",
		"mode":   "media",
	})
	if queue.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queue.Code, queue.Body.String())
	}
	var queuedState CastQueueResponse
	decodeCastTestJSON(t, queue.Body, &queuedState)
	start := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/start", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  file.Name,
		"source": "手机文件",
		"mode":   "media",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start cast status=%d body=%s", start.Code, start.Body.String())
	}
	if _, err := application.store.RememberCastHistory(store.CastHistoryItem{
		URL:   "https://example.com/keep-history.mp4",
		Title: "Keep History",
		Mode:  "media",
	}); err != nil {
		t.Fatalf("save external history: %v", err)
	}
	if favorites := application.store.CastFavorites(); len(favorites) != 2 {
		t.Fatalf("expected local media and external favorites before delete: %+v", favorites)
	}
	if history := application.store.CastHistory(); len(history) != 2 {
		t.Fatalf("expected local media and external history before delete: %+v", history)
	}

	remove := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/delete", device.Token, map[string]any{
		"id": file.ID,
	})
	if remove.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", remove.Code, remove.Body.String())
	}
	if favorites := application.store.CastFavorites(); len(favorites) != 1 || favorites[0].URL != "https://example.com/keep.mp4" {
		t.Fatalf("only local media favorite should be removed after file delete: %+v", favorites)
	}
	if history := application.store.CastHistory(); len(history) != 1 || history[0].URL != "https://example.com/keep-history.mp4" {
		t.Fatalf("only local media history should be removed after file delete: %+v", history)
	}
	if queue := application.currentCastQueue(); len(queue.Items) != 0 || queue.LastChange == nil || queue.LastChange.Action != "清理失效内容" || queue.LastChange.UndoAvailable {
		t.Fatalf("local media queue item should be removed and undo invalidated after file delete: %+v", queue)
	}
	undo := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", device.Token, map[string]any{"revision": queuedState.Revision})
	if undo.Code != http.StatusConflict {
		t.Fatalf("deleted file queue undo status=%d body=%s", undo.Code, undo.Body.String())
	}
	if status := application.currentCastStatus(); status.Active || status.URL != "" || status.Title != "" || status.Error != "源文件已删除" {
		t.Fatalf("local media active cast should be stopped and cleared after file delete: %+v", status)
	}
}

func TestRemovingCurrentSharedPageCastClosesDedicatedWindow(t *testing.T) {
	t.Parallel()

	executor := newCastLifecycleExecutor()
	application := newMacroTestApp(t, executor)
	fileID := "page-file"
	mediaURL := application.primaryURL + "/api/files/media?id=" + fileID
	start := doCastTestRequest(t, application.Routes(), http.MethodPost, "/api/cast/start", map[string]any{
		"url":  mediaURL,
		"mode": "page",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	summary, err := application.removeSharedFileCastReferences(fileID)
	if err != nil {
		t.Fatalf("remove shared-file cast references: %v", err)
	}
	if !summary.Current {
		t.Fatalf("current shared-file cast was not removed: %+v", summary)
	}
	status := application.currentCastStatus()
	if status.Active || status.ReceiverKind != "" || status.ReceiverDisplayWidth != 0 {
		t.Fatalf("shared-file removal left cast receiver state behind: %+v", status)
	}
	executor.assertCalls(t, []string{"open-page:", "close-page"})
}

func TestRemovingCurrentSharedTauriMediaDoesNotTouchChromiumProfiles(t *testing.T) {
	t.Parallel()

	executor := newCastLifecycleExecutor()
	application := newMacroTestApp(t, executor)
	fileID := "tauri-media-file"
	mediaURL := application.primaryURL + "/api/files/media?id=" + fileID
	startClaimedTauriMedia(t, application.Routes(), mediaURL)
	summary, err := application.removeSharedFileCastReferences(fileID)
	if err != nil {
		t.Fatalf("remove shared-file Tauri cast references: %v", err)
	}
	if !summary.Current {
		t.Fatalf("current Tauri shared-file cast was not removed: %+v", summary)
	}
	if status := application.currentCastStatus(); status.Active || status.CleanupPending {
		t.Fatalf("Tauri shared-file removal left a cleanup blocker: %+v", status)
	}
	executor.assertCalls(t, nil)
}

func TestRemovingSharedPageKeepsFailedExactCleanupBlockedUntilRetry(t *testing.T) {
	t.Parallel()

	executor := newCastLifecycleExecutor()
	application := newMacroTestApp(t, executor)
	fileID := "page-cleanup-retry-file"
	mediaURL := application.primaryURL + "/api/files/media?id=" + fileID
	start := doCastTestRequest(t, application.Routes(), http.MethodPost, "/api/cast/start", map[string]any{
		"url":  mediaURL,
		"mode": "page",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	executor.mu.Lock()
	executor.failCalls = map[string]error{"close-page": errors.New("page profile still running")}
	executor.mu.Unlock()
	if stopped := application.stopCast("file-cleanup-test"); !stopped.CleanupPending {
		t.Fatalf("initial page cleanup failure was not retained: %+v", stopped)
	}

	summary, err := application.removeSharedFileCastReferences(fileID)
	if err != nil {
		t.Fatalf("remove shared-file references: %v", err)
	}
	if !summary.Current {
		t.Fatalf("stopped shared-file cast was not matched: %+v", summary)
	}
	if status := application.currentCastStatus(); !status.CleanupPending || status.PresentationStatus != "error" {
		t.Fatalf("file removal bypassed failed page cleanup blocker: %+v", status)
	}

	executor.mu.Lock()
	executor.failCalls = nil
	executor.mu.Unlock()
	if retried := application.stopCast("file-cleanup-retry"); retried.CleanupPending || retried.PresentationStatus != "stopped" {
		t.Fatalf("exact page cleanup retry did not converge: %+v", retried)
	}
	executor.assertCalls(t, []string{"open-page:", "close-page", "close-page", "close-page"})
}

func TestRemovingSharedMediaAfterPageTransitionFailureRetriesOnlyPageProfile(t *testing.T) {
	t.Parallel()

	executor := newCastLifecycleExecutor()
	application := newMacroTestApp(t, executor)
	fileID := "page-to-media-cleanup-file"
	mediaURL := application.primaryURL + "/api/files/media?id=" + fileID
	page := doCastTestRequest(t, application.Routes(), http.MethodPost, "/api/cast/start", map[string]any{
		"url":  mediaURL,
		"mode": "page",
	})
	if page.Code != http.StatusOK {
		t.Fatalf("page start status=%d body=%s", page.Code, page.Body.String())
	}
	executor.mu.Lock()
	executor.failCalls = map[string]error{"close-page": errors.New("old page profile still running")}
	executor.mu.Unlock()
	media := doCastTestRequest(t, application.Routes(), http.MethodPost, "/api/cast/start", map[string]any{
		"url":  mediaURL,
		"mode": "media",
	})
	var failed CastStatus
	decodeCastTestJSON(t, media.Body, &failed)
	if media.Code != http.StatusOK || !failed.CleanupPending || failed.Mode != "media" {
		t.Fatalf("page-to-media cleanup failure was not retained status=%d cast=%+v", media.Code, failed)
	}

	executor.mu.Lock()
	executor.failCalls = nil
	executor.mu.Unlock()
	summary, err := application.removeSharedFileCastReferences(fileID)
	if err != nil {
		t.Fatalf("remove shared-file references: %v", err)
	}
	if !summary.Current {
		t.Fatalf("failed media transition was not matched: %+v", summary)
	}
	if status := application.currentCastStatus(); status.Active || status.CleanupPending || status.PresentationStatus != "stopped" {
		t.Fatalf("exact pending page cleanup did not converge after file removal: %+v", status)
	}
	executor.assertCalls(t, []string{"open-page:", "close-page", "close-page"})
}

func TestFileDeleteBatchRemovesSelectedFilesAndLocalMediaCastReferences(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	mediaUpload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "movie.mp4", "fake mp4 bytes")
	if mediaUpload.Code != http.StatusCreated {
		t.Fatalf("media upload status=%d body=%s", mediaUpload.Code, mediaUpload.Body.String())
	}
	textUpload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "notes.txt", "notes")
	if textUpload.Code != http.StatusCreated {
		t.Fatalf("text upload status=%d body=%s", textUpload.Code, textUpload.Body.String())
	}
	keepUpload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "keep.mp3", "keep bytes")
	if keepUpload.Code != http.StatusCreated {
		t.Fatalf("keep upload status=%d body=%s", keepUpload.Code, keepUpload.Body.String())
	}
	var mediaFile SharedFile
	var textFile SharedFile
	var keepFile SharedFile
	decodeCastTestJSON(t, mediaUpload.Body, &mediaFile)
	decodeCastTestJSON(t, textUpload.Body, &textFile)
	decodeCastTestJSON(t, keepUpload.Body, &keepFile)
	mediaURL := application.primaryURL + mediaFile.StreamURL

	if response := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/save", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  mediaFile.Name,
		"source": "手机文件",
		"mode":   "media",
	}); response.Code != http.StatusOK {
		t.Fatalf("save favorite status=%d body=%s", response.Code, response.Body.String())
	}
	if response := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/queue", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  mediaFile.Name,
		"source": "手机文件",
		"mode":   "media",
	}); response.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", response.Code, response.Body.String())
	}
	if response := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/start", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  mediaFile.Name,
		"source": "手机文件",
		"mode":   "media",
	}); response.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", response.Code, response.Body.String())
	}

	remove := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/delete-batch", device.Token, map[string]any{
		"ids": []string{mediaFile.ID, textFile.ID},
	})
	if remove.Code != http.StatusOK {
		t.Fatalf("batch delete status=%d body=%s", remove.Code, remove.Body.String())
	}
	var payload struct {
		OK         bool `json:"ok"`
		Count      int  `json:"count"`
		References int  `json:"references"`
	}
	decodeCastTestJSON(t, remove.Body, &payload)
	if !payload.OK || payload.Count != 2 || payload.References == 0 {
		t.Fatalf("unexpected batch delete payload: %+v", payload)
	}
	if download := doFileDownloadRequest(t, handler, mediaFile.ID, device.Token); download.Code != http.StatusNotFound {
		t.Fatalf("media file should be gone, status=%d body=%s", download.Code, download.Body.String())
	}
	if download := doFileDownloadRequest(t, handler, textFile.ID, device.Token); download.Code != http.StatusNotFound {
		t.Fatalf("text file should be gone, status=%d body=%s", download.Code, download.Body.String())
	}
	if download := doFileDownloadRequest(t, handler, keepFile.ID, device.Token); download.Code != http.StatusOK || download.Body.String() != "keep bytes" {
		t.Fatalf("unselected file should remain, status=%d body=%s", download.Code, download.Body.String())
	}
	if favorites := application.store.CastFavorites(); len(favorites) != 0 {
		t.Fatalf("local media favorite should be removed after batch delete: %+v", favorites)
	}
	if queue := application.currentCastQueue(); len(queue.Items) != 0 {
		t.Fatalf("local media queue item should be removed after batch delete: %+v", queue)
	}
	if status := application.currentCastStatus(); status.Active || status.URL != "" || status.Title != "" || status.Error != "源文件已删除" {
		t.Fatalf("local media active cast should be stopped after batch delete: %+v", status)
	}
}

func TestFileClearRemovesAllFilesAndLocalMediaCastReferences(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	firstUpload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "first.mp4", "first bytes")
	if firstUpload.Code != http.StatusCreated {
		t.Fatalf("first upload status=%d body=%s", firstUpload.Code, firstUpload.Body.String())
	}
	secondUpload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "second.txt", "second bytes")
	if secondUpload.Code != http.StatusCreated {
		t.Fatalf("second upload status=%d body=%s", secondUpload.Code, secondUpload.Body.String())
	}
	var first SharedFile
	var second SharedFile
	decodeCastTestJSON(t, firstUpload.Body, &first)
	decodeCastTestJSON(t, secondUpload.Body, &second)
	mediaURL := application.primaryURL + first.StreamURL

	if response := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/save", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  first.Name,
		"source": "手机文件",
		"mode":   "media",
	}); response.Code != http.StatusOK {
		t.Fatalf("save local favorite status=%d body=%s", response.Code, response.Body.String())
	}
	if response := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/save", device.Token, map[string]any{
		"url":   "https://example.com/keep.mp4",
		"title": "Keep Favorite",
		"mode":  "media",
	}); response.Code != http.StatusOK {
		t.Fatalf("save external favorite status=%d body=%s", response.Code, response.Body.String())
	}
	if response := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/queue", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  first.Name,
		"source": "手机文件",
		"mode":   "media",
	}); response.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", response.Code, response.Body.String())
	}
	if response := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/start", device.Token, map[string]any{
		"url":    mediaURL,
		"title":  first.Name,
		"source": "手机文件",
		"mode":   "media",
	}); response.Code != http.StatusOK {
		t.Fatalf("start cast status=%d body=%s", response.Code, response.Body.String())
	}
	if _, err := application.store.RememberCastHistory(store.CastHistoryItem{
		URL:   "https://example.com/keep-history.mp4",
		Title: "Keep History",
		Mode:  "media",
	}); err != nil {
		t.Fatalf("save external history: %v", err)
	}

	clear := doJSONTestRequest(t, handler, http.MethodPost, "/api/files/clear", device.Token, nil)
	if clear.Code != http.StatusOK {
		t.Fatalf("clear status=%d body=%s", clear.Code, clear.Body.String())
	}
	var payload struct {
		OK         bool `json:"ok"`
		Count      int  `json:"count"`
		References int  `json:"references"`
	}
	decodeCastTestJSON(t, clear.Body, &payload)
	if !payload.OK || payload.Count != 2 || payload.References == 0 {
		t.Fatalf("unexpected clear payload: %+v", payload)
	}
	list := doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed struct {
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, list.Body, &listed)
	if len(listed.Files) != 0 {
		t.Fatalf("files should be empty after clear: %+v", listed.Files)
	}
	if download := doFileDownloadRequest(t, handler, first.ID, device.Token); download.Code != http.StatusNotFound {
		t.Fatalf("first file should be gone, status=%d body=%s", download.Code, download.Body.String())
	}
	if download := doFileDownloadRequest(t, handler, second.ID, device.Token); download.Code != http.StatusNotFound {
		t.Fatalf("second file should be gone, status=%d body=%s", download.Code, download.Body.String())
	}
	if favorites := application.store.CastFavorites(); len(favorites) != 1 || favorites[0].URL != "https://example.com/keep.mp4" {
		t.Fatalf("only external favorite should remain after clear: %+v", favorites)
	}
	if history := application.store.CastHistory(); len(history) != 1 || history[0].URL != "https://example.com/keep-history.mp4" {
		t.Fatalf("only external history should remain after clear: %+v", history)
	}
	if queue := application.currentCastQueue(); len(queue.Items) != 0 {
		t.Fatalf("local media queue should be empty after clear: %+v", queue)
	}
	if status := application.currentCastStatus(); status.Active || status.URL != "" || status.Title != "" || status.Error != "源文件已删除" {
		t.Fatalf("local media cast should be stopped and cleared after clear: %+v", status)
	}
}

func TestPairSetsAuthCookieForShareTarget(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()

	pair := doJSONTestRequest(t, handler, http.MethodPost, "/api/pair", "", map[string]any{
		"code":  application.pairCodeValue(),
		"label": "Sofa Phone",
	})
	if pair.Code != http.StatusCreated {
		t.Fatalf("pair status=%d body=%s", pair.Code, pair.Body.String())
	}
	found := false
	for _, cookie := range pair.Result().Cookies() {
		if cookie.Name == authCookieName && cookie.Value != "" && cookie.Path == "/" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("pair response did not set %s cookie: %+v", authCookieName, pair.Result().Cookies())
	}
}

func TestRemoteShareTargetUploadsMediaWithAuthCookie(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doRemoteShareTargetFileRequest(t, handler, device.Token, "shared.mp4", "fake mp4 bytes")
	if upload.Code != http.StatusSeeOther {
		t.Fatalf("share target status=%d body=%s", upload.Code, upload.Body.String())
	}
	location := upload.Header().Get("Location")
	parsed, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse redirect location %q: %v", location, err)
	}
	if parsed.Path != "/remote" || parsed.Query().Get("panel") != "files" || parsed.Query().Get("castSharedFile") != "1" {
		t.Fatalf("unexpected redirect location: %s", location)
	}
	sharedID := parsed.Query().Get("sharedFile")
	if sharedID == "" {
		t.Fatalf("redirect missing sharedFile id: %s", location)
	}

	list := doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed struct {
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, list.Body, &listed)
	if len(listed.Files) != 1 || listed.Files[0].ID != sharedID || !listed.Files[0].Castable {
		t.Fatalf("unexpected shared file list: %+v, sharedID=%s", listed.Files, sharedID)
	}
}

func TestRemoteShareTargetUploadsMultipleMediaFiles(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doRemoteShareTargetFilesRequest(t, handler, device.Token, []multipartTestFile{
		{filename: "first.mp4", content: "first mp4 bytes"},
		{filename: "second.mp4", content: "second mp4 bytes"},
	})
	if upload.Code != http.StatusSeeOther {
		t.Fatalf("share target status=%d body=%s", upload.Code, upload.Body.String())
	}
	location := upload.Header().Get("Location")
	parsed, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse redirect location %q: %v", location, err)
	}
	sharedIDs := strings.Split(parsed.Query().Get("sharedFiles"), ",")
	if parsed.Path != "/remote" || parsed.Query().Get("castSharedFile") != "1" || len(sharedIDs) != 2 {
		t.Fatalf("unexpected multi-file redirect location: %s", location)
	}
	if parsed.Query().Get("sharedFile") != sharedIDs[0] {
		t.Fatalf("sharedFile should mirror first sharedFiles id: %s", location)
	}

	list := doJSONTestRequest(t, handler, http.MethodGet, "/api/files", device.Token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", list.Code, list.Body.String())
	}
	var listed struct {
		Files []SharedFile `json:"files"`
	}
	decodeCastTestJSON(t, list.Body, &listed)
	if len(listed.Files) != 2 {
		t.Fatalf("expected 2 shared files, got %+v", listed.Files)
	}
	for _, file := range listed.Files {
		if !file.Castable {
			t.Fatalf("expected castable shared file: %+v", file)
		}
	}
}

func TestRemoteShareTargetWithoutCookieDoesNotUploadFile(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()

	upload := doRemoteShareTargetFileRequest(t, handler, "", "shared.mp4", "fake mp4 bytes")
	if upload.Code != http.StatusSeeOther {
		t.Fatalf("share target status=%d body=%s", upload.Code, upload.Body.String())
	}
	location := upload.Header().Get("Location")
	parsed, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse redirect location %q: %v", location, err)
	}
	if parsed.Query().Get("shareError") == "" {
		t.Fatalf("expected shareError redirect, got %s", location)
	}
	if files := application.listSharedFiles(); len(files) != 0 {
		t.Fatalf("unauthenticated share target uploaded files: %+v", files)
	}
}

func TestRemoteShareTargetRedirectsSharedURL(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()

	share := doRemoteShareTargetFieldsRequest(t, handler, map[string]string{
		"title": "Example Clip",
		"text":  "Watch https://example.com/movie.mp4",
	})
	if share.Code != http.StatusSeeOther {
		t.Fatalf("share target status=%d body=%s", share.Code, share.Body.String())
	}
	location := share.Header().Get("Location")
	parsed, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse redirect location %q: %v", location, err)
	}
	if parsed.Path != "/remote" || parsed.Query().Get("panel") != "cast" || parsed.Query().Get("group") != "start" {
		t.Fatalf("unexpected redirect location: %s", location)
	}
	if parsed.Query().Get("url") != "https://example.com/movie.mp4" || parsed.Query().Get("title") != "Example Clip" {
		t.Fatalf("unexpected shared URL redirect params: %s", location)
	}
}

func TestFileMediaSupportsHeadAndRangeRequests(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	upload := doMultipartFileRequest(t, handler, "/api/files", device.Token, "movie.mp4", "0123456789abcdef")
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", upload.Code, upload.Body.String())
	}
	var file SharedFile
	decodeCastTestJSON(t, upload.Body, &file)

	head := doFileMediaRequestWithHeaders(t, handler, http.MethodHead, file.ID, device.Token, nil)
	if head.Code != http.StatusOK {
		t.Fatalf("head status=%d body=%s", head.Code, head.Body.String())
	}
	if head.Body.Len() != 0 {
		t.Fatalf("HEAD response should not include a body: %q", head.Body.String())
	}
	if contentLength := head.Header().Get("Content-Length"); contentLength != "16" {
		t.Fatalf("unexpected HEAD content length: %q", contentLength)
	}
	if contentType := head.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "video/mp4") {
		t.Fatalf("expected video/mp4 HEAD content type, got %s", contentType)
	}

	rangeResponse := doFileMediaRequestWithHeaders(t, handler, http.MethodGet, file.ID, device.Token, map[string]string{
		"Range": "bytes=4-9",
	})
	if rangeResponse.Code != http.StatusPartialContent {
		t.Fatalf("range status=%d body=%s", rangeResponse.Code, rangeResponse.Body.String())
	}
	if rangeResponse.Body.String() != "456789" {
		t.Fatalf("unexpected range body: %q", rangeResponse.Body.String())
	}
	if contentRange := rangeResponse.Header().Get("Content-Range"); contentRange != "bytes 4-9/16" {
		t.Fatalf("unexpected content range: %s", contentRange)
	}
	if acceptRanges := rangeResponse.Header().Get("Accept-Ranges"); acceptRanges != "bytes" {
		t.Fatalf("expected byte range support header, got %s", acceptRanges)
	}
}

func doMultipartFileRequest(t *testing.T, handler http.Handler, path, token, filename, content string) *httptest.ResponseRecorder {
	t.Helper()
	return doMultipartFileRequestWithFields(t, handler, path, token, filename, content, nil)
}

func doMultipartFileRequestWithFields(t *testing.T, handler http.Handler, path, token, filename, content string, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("write field %s: %v", key, err)
		}
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.RemoteAddr = "192.168.1.44:12345"
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("X-CAATV-Token", token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doRemoteShareTargetFileRequest(t *testing.T, handler http.Handler, token, filename, content string) *httptest.ResponseRecorder {
	t.Helper()
	return doRemoteShareTargetFilesRequest(t, handler, token, []multipartTestFile{{filename: filename, content: content}})
}

type multipartTestFile struct {
	filename string
	content  string
	path     string
}

func doMultipartFilesRequest(t *testing.T, handler http.Handler, path, token string, files []multipartTestFile) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, file := range files {
		part, err := writer.CreateFormFile("file", file.filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write([]byte(file.content)); err != nil {
			t.Fatalf("write form file: %v", err)
		}
		if err := writer.WriteField("path", file.path); err != nil {
			t.Fatalf("write path field: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.RemoteAddr = "192.168.1.44:12345"
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("X-CAATV-Token", token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doRemoteShareTargetFilesRequest(t *testing.T, handler http.Handler, token string, files []multipartTestFile) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, file := range files {
		part, err := writer.CreateFormFile("file", file.filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write([]byte(file.content)); err != nil {
			t.Fatalf("write form file: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/remote", &body)
	req.RemoteAddr = "192.168.1.44:12345"
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.AddCookie(&http.Cookie{Name: authCookieName, Value: token})
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doRemoteShareTargetFieldsRequest(t *testing.T, handler http.Handler, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("write field %s: %v", key, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/remote", &body)
	req.RemoteAddr = "192.168.1.44:12345"
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doFileMediaRequest(t *testing.T, handler http.Handler, id, token string) *httptest.ResponseRecorder {
	t.Helper()
	return doFileMediaRequestWithHeaders(t, handler, http.MethodGet, id, token, nil)
}

func doFileMediaRequestWithHeaders(t *testing.T, handler http.Handler, method, id, token string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/api/files/media?id="+id+"&token="+token, nil)
	req.RemoteAddr = "192.168.1.44:12345"
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doFileDownloadRequest(t *testing.T, handler http.Handler, id, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/files/download?id="+id+"&token="+token, nil)
	req.RemoteAddr = "192.168.1.44:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doFileDownloadBatchRequest(t *testing.T, handler http.Handler, ids []string, token string) *httptest.ResponseRecorder {
	t.Helper()
	return doJSONTestRequest(t, handler, http.MethodPost, "/api/files/download-batch", token, map[string]any{
		"ids": ids,
	})
}

func readZipEntries(t *testing.T, payload []byte) map[string]string {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	entries := map[string]string{}
	for _, entry := range reader.File {
		opened, err := entry.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", entry.Name, err)
		}
		bytes, readErr := io.ReadAll(opened)
		closeErr := opened.Close()
		if readErr != nil {
			t.Fatalf("read zip entry %s: %v", entry.Name, readErr)
		}
		if closeErr != nil {
			t.Fatalf("close zip entry %s: %v", entry.Name, closeErr)
		}
		entries[entry.Name] = string(bytes)
	}
	return entries
}
