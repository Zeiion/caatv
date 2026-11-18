package app

import (
	"bytes"
	"image/png"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"testing/fstest"
)

func TestDLNAIconsUseSharedBrandAssets(t *testing.T) {
	application := newCastTestApp(t)
	for _, size := range []int{48, 120} {
		path := "/dlna/icon.png"
		if size == 120 {
			path = "/dlna/icon-120.png"
		}
		asset, err := fs.ReadFile(application.staticFS, "assets/icon-"+strconv.Itoa(size)+".png")
		if err != nil {
			t.Fatal(err)
		}
		config, err := png.DecodeConfig(bytes.NewReader(asset))
		if err != nil || config.Width != size || config.Height != size {
			t.Fatalf("icon %d dimensions=%+v err=%v", size, config, err)
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			response := httptest.NewRecorder()
			application.Routes().ServeHTTP(response, httptest.NewRequest(method, path, nil))
			if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "image/png" {
				t.Fatalf("%s %s: status=%d headers=%v", method, path, response.Code, response.Header())
			}
			if response.Header().Get("Content-Length") != strconv.Itoa(len(asset)) {
				t.Fatalf("%s %s: incorrect content length", method, path)
			}
			if method == http.MethodGet && !bytes.Equal(response.Body.Bytes(), asset) {
				t.Fatalf("%s differs from the shared brand asset", path)
			}
			if method == http.MethodHead && response.Body.Len() != 0 {
				t.Fatalf("HEAD %s returned a response body", path)
			}
		}
	}
}

func TestDLNAIconMissingAssetReturnsError(t *testing.T) {
	application := newCastTestApp(t)
	application.staticFS = fstest.MapFS{}
	response := httptest.NewRecorder()
	application.handleDLNAIcon(response, httptest.NewRequest(http.MethodGet, "/dlna/icon.png", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("missing icon status=%d", response.Code)
	}
}
