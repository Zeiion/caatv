package app

import (
	"caatv/internal/store"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func (a *App) handleRemotePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/remote" {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		a.handleRemoteShareTarget(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.serveStatic(w, "index.html", "text/html; charset=utf-8")
}

func (a *App) handleRemoteShareTarget(w http.ResponseWriter, r *http.Request) {
	device, paired, pairError := a.shareTargetDevice(r)
	if paired {
		files, err := a.saveSharedFiles(w, r, device.Label)
		if err == nil {
			if device.Token != "" {
				_ = a.store.TouchDevice(device.Token)
			}
			ids := make([]string, 0, len(files))
			castable := false
			for _, file := range files {
				ids = append(ids, file.ID)
				if file.Castable {
					castable = true
				}
			}
			a.logEvent("分享文件已上传：%d 个（%s）", len(files), device.Label)
			params := url.Values{}
			params.Set("panel", "files")
			params.Set("group", "all")
			params.Set("sharedFile", files[0].ID)
			params.Set("sharedFiles", strings.Join(ids, ","))
			if castable {
				params.Set("castSharedFile", "1")
			}
			http.Redirect(w, r, "/remote?"+params.Encode(), http.StatusSeeOther)
			return
		}
		if !strings.Contains(err.Error(), "请选择要上传的文件") {
			a.redirectRemoteShareError(w, r, err.Error())
			return
		}
	} else if r.ContentLength > 1<<20 {
		a.redirectRemoteShareError(w, r, pairError)
		return
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		_ = r.ParseMultipartForm(1 << 20)
	}

	sharedURL := firstNonEmpty(
		strings.TrimSpace(r.FormValue("url")),
		firstURLInText(r.FormValue("text")),
		firstURLInText(r.FormValue("share")),
		firstURLInText(r.FormValue("body")),
	)
	if sharedURL == "" {
		a.redirectRemoteShareError(w, r, firstNonEmpty(pairError, "分享内容里没有可投屏链接或文件"))
		return
	}

	params := url.Values{}
	params.Set("panel", "cast")
	params.Set("group", "start")
	params.Set("url", sharedURL)
	if title := strings.TrimSpace(firstNonEmpty(r.FormValue("title"), r.FormValue("name"))); title != "" {
		params.Set("title", trimRunes(title, 80))
	}
	http.Redirect(w, r, "/remote?"+params.Encode(), http.StatusSeeOther)
}

func (a *App) shareTargetDevice(r *http.Request) (store.PairedDevice, bool, string) {
	if isHostLocalRequest(r) {
		return store.PairedDevice{Label: "Host Console"}, true, ""
	}
	token := tokenFromRequest(r)
	if token == "" {
		return store.PairedDevice{}, false, "请先打开 CAATV 完成配对"
	}
	device, ok := a.store.ValidateToken(token)
	if !ok {
		return store.PairedDevice{}, false, "设备令牌无效，请重新配对"
	}
	return device, true, ""
}

func (a *App) redirectRemoteShareError(w http.ResponseWriter, r *http.Request, message string) {
	params := url.Values{}
	params.Set("panel", "files")
	params.Set("group", "all")
	params.Set("shareError", firstNonEmpty(message, "分享失败"))
	http.Redirect(w, r, "/remote?"+params.Encode(), http.StatusSeeOther)
}

func (a *App) handleHostPage(w http.ResponseWriter, r *http.Request) {
	a.serveStatic(w, "host.html", "text/html; charset=utf-8")
}

func (a *App) handleDesktopPage(w http.ResponseWriter, r *http.Request) {
	a.serveStatic(w, "desktop.html", "text/html; charset=utf-8")
}

func (a *App) handleCastPage(w http.ResponseWriter, r *http.Request) {
	a.serveStatic(w, "cast.html", "text/html; charset=utf-8")
}

func (a *App) handleStaticFile(name, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.serveStatic(w, name, contentType)
	}
}

func (a *App) handleAndroidAppDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := fs.ReadFile(a.staticFS, androidAppDownloadPath)
	if err != nil {
		a.logger.Printf("android app download missing: %v", err)
		http.Error(w, "Android app package is not available", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, androidAppFilename))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "no-cache")
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data)
}

func (a *App) serveStatic(w http.ResponseWriter, name, contentType string) {
	bytes, err := fs.ReadFile(a.staticFS, name)
	if err != nil {
		http.Error(w, "missing asset", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	if name == "sw.js" {
		w.Header().Set("Cache-Control", "no-cache")
	}
	_, _ = w.Write(bytes)
}

func mustSub(root fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(root, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
