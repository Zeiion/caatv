package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAndroidAppDownload(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/downloads/caatv-android.apk", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("GET status=%d body=%s", get.Code, get.Body.String())
	}
	if contentType := get.Header().Get("Content-Type"); contentType != "application/vnd.android.package-archive" {
		t.Fatalf("unexpected content type %q", contentType)
	}
	if disposition := get.Header().Get("Content-Disposition"); !strings.Contains(disposition, androidAppFilename) {
		t.Fatalf("unexpected content disposition %q", disposition)
	}
	if get.Body.Len() < 100_000 || !strings.HasPrefix(get.Body.String(), "PK") {
		t.Fatalf("download does not look like an APK: %d bytes", get.Body.Len())
	}

	head := httptest.NewRecorder()
	handler.ServeHTTP(head, httptest.NewRequest(http.MethodHead, "/downloads/caatv-android.apk", nil))
	if head.Code != http.StatusOK || head.Body.Len() != 0 || head.Header().Get("Content-Length") != get.Header().Get("Content-Length") {
		t.Fatalf("unexpected HEAD response: status=%d bytes=%d length=%q", head.Code, head.Body.Len(), head.Header().Get("Content-Length"))
	}

	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/downloads/caatv-android.apk", nil))
	if post.Code != http.StatusMethodNotAllowed || post.Header().Get("Allow") != "GET, HEAD" {
		t.Fatalf("unexpected POST response: status=%d allow=%q", post.Code, post.Header().Get("Allow"))
	}
}
