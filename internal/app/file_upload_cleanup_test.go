package app

import (
	"net/http"
	"os"
	"testing"
)

func TestFileUploadFailureRemovesPartialFiles(t *testing.T) {
	for _, batch := range []bool{false, true} {
		name := "single"
		if batch {
			name = "batch rollback"
		}
		t.Run(name, func(t *testing.T) {
			application := newMacroTestApp(t, &recordingExecutor{})
			device, err := application.store.PairDevice("Test Phone")
			if err != nil {
				t.Fatal(err)
			}
			files := []multipartTestFile{{filename: "empty.txt", content: ""}}
			path := "/api/files"
			if batch {
				path = "/api/files/batch"
				files = append([]multipartTestFile{{filename: "first.txt", content: "valid bytes"}}, files...)
			}
			response := doMultipartFilesRequest(t, application.Routes(), path, device.Token, files)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("empty upload status=%d body=%s", response.Code, response.Body.String())
			}
			entries, err := os.ReadDir(application.sharedFilesDir())
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 {
				t.Fatalf("failed upload left %d files on disk: %v", len(entries), entries)
			}
		})
	}
}
