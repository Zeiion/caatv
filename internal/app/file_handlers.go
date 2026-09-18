package app

import (
	"archive/zip"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
)

func (a *App) handleFiles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !a.requireFileAccess(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"files": a.listSharedFiles()})
	case http.MethodPost:
		device, ok := a.requireFileManager(w, r)
		if !ok {
			return
		}
		file, err := a.saveSharedFile(w, r, device.Label)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		_ = a.store.TouchDevice(device.Token)
		a.logEvent("文件已上传：%s（%s）", file.Name, device.Label)
		writeJSON(w, http.StatusCreated, file)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleFilesBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	device, ok := a.requireFileManager(w, r)
	if !ok {
		return
	}
	files, err := a.saveSharedFiles(w, r, device.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	_ = a.store.TouchDevice(device.Token)
	a.logEvent("文件已批量上传：%d 个（%s）", len(files), device.Label)
	writeJSON(w, http.StatusCreated, map[string]any{"files": files, "count": len(files)})
}

func (a *App) handleFileRename(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	var req fileRenameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "文件名不能为空"})
		return
	}
	file, oldName, err := a.renameSharedFile(strings.TrimSpace(req.ID), req.Name)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "文件不存在" || err.Error() == "文件 ID 无效" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if summary, err := a.syncSharedFileCastTitles(file); err != nil {
		a.logger.Printf("sync file cast titles failed: %v", err)
	} else if summary.Total() > 0 {
		a.logEvent("本地媒体投屏标题已同步：%s（%d 处）", file.Name, summary.Total())
	}
	if oldName == file.Name {
		a.logEvent("文件名已确认：%s", file.Name)
	} else {
		a.logEvent("文件已重命名：%s -> %s", oldName, file.Name)
	}
	writeJSON(w, http.StatusOK, file)
}

func (a *App) handleFileDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	var req fileDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	file, err := a.deleteSharedFile(strings.TrimSpace(req.ID))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if summary, err := a.removeSharedFileCastReferences(file.ID); err != nil {
		a.logger.Printf("remove file cast references failed: %v", err)
	} else if summary.Total() > 0 {
		a.logEvent("本地媒体投屏引用已同步移除：%s（%d 处）", file.Name, summary.Total())
	}
	a.logEvent("文件已删除：%s", file.Name)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleFileDeleteBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	var req fileDeleteBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if len(req.IDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请选择要删除的文件"})
		return
	}
	files, err := a.deleteSharedFiles(req.IDs)
	references := 0
	for _, file := range files {
		if summary, err := a.removeSharedFileCastReferences(file.ID); err != nil {
			a.logger.Printf("remove file cast references failed: %v", err)
		} else {
			references += summary.Total()
		}
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(files) > 0 {
		if references > 0 {
			a.logEvent("文件已批量删除：%d 个，投屏引用 %d 处", len(files), references)
		} else {
			a.logEvent("文件已批量删除：%d 个", len(files))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": len(files), "references": references})
}

func (a *App) handleFileMoveBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	var req fileMoveBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if len(req.IDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请选择要移动的文件"})
		return
	}
	files, folder, err := a.moveSharedFiles(req.IDs, req.Folder)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(files) > 0 {
		if folder == "" {
			a.logEvent("文件已移动到根目录：%d 个", len(files))
		} else {
			a.logEvent("文件已移动到目录：%s（%d 个）", folder, len(files))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": len(files), "folder": folder, "files": files})
}

func (a *App) handleFileClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	files, err := a.clearSharedFiles()
	references := 0
	for _, file := range files {
		if summary, err := a.removeSharedFileCastReferences(file.ID); err != nil {
			a.logger.Printf("remove file cast references failed: %v", err)
		} else {
			references += summary.Total()
		}
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(files) > 0 {
		if references > 0 {
			a.logEvent("文件已清空：%d 个，投屏引用 %d 处", len(files), references)
		} else {
			a.logEvent("文件已清空：%d 个", len(files))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": len(files), "references": references})
}

func (a *App) handleFileDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireFileAccess(w, r) {
		return
	}
	file, path, err := a.sharedFileByID(strings.TrimSpace(r.URL.Query().Get("id")))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Disposition", contentDispositionAttachment(file.Name))
	http.ServeFile(w, r, path)
}

func (a *App) handleFileDownloadBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireFileAccess(w, r) {
		return
	}

	var req fileDownloadBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if len(req.IDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请选择要下载的文件"})
		return
	}
	entries, err := a.sharedFileArchiveEntries(req.IDs)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(entries) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "文件不存在"})
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", contentDispositionAttachment("caatv-files.zip"))
	w.Header().Set("Cache-Control", "no-store")
	archive := zip.NewWriter(w)
	for _, entry := range entries {
		header, err := zip.FileInfoHeader(entry.Info)
		if err != nil {
			_ = archive.Close()
			a.logger.Printf("create zip header failed: %v", err)
			return
		}
		header.Name = entry.ArchiveName
		header.Method = zip.Deflate
		part, err := archive.CreateHeader(header)
		if err != nil {
			_ = archive.Close()
			a.logger.Printf("create zip entry failed: %v", err)
			return
		}
		input, err := os.Open(entry.Path)
		if err != nil {
			_ = archive.Close()
			a.logger.Printf("open zip source failed: %v", err)
			return
		}
		_, copyErr := io.Copy(part, input)
		closeErr := input.Close()
		if copyErr != nil || closeErr != nil {
			_ = archive.Close()
			if copyErr != nil {
				a.logger.Printf("copy zip source failed: %v", copyErr)
			} else {
				a.logger.Printf("close zip source failed: %v", closeErr)
			}
			return
		}
	}
	if err := archive.Close(); err != nil {
		a.logger.Printf("close zip archive failed: %v", err)
		return
	}
	a.logEvent("文件已打包下载：%d 个", len(entries))
}

func (a *App) handleFileMedia(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireFileMediaAccess(w, r) {
		return
	}
	file, path, err := a.sharedFileByID(strings.TrimSpace(r.URL.Query().Get("id")))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !file.Castable {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "文件不是可投屏的音视频"})
		return
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
}
