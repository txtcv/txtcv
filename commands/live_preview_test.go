package commands

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestLivePreviewReload(t *testing.T) {
	for _, ext := range []string{"yaml", "json"} {
		t.Run(ext, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cv."+ext)
			save := func(content string) {
				t.Helper()
				if err := os.WriteFile(path+".tmp", []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(path+".tmp", path); err != nil {
					t.Fatal(err)
				}
			}
			// JSON is valid YAML too.
			const original = `{"basics":{"name":"Original Name"}}`
			save(original)
			var logs bytes.Buffer
			preview := &livePreview{path: path, logger: log.New(&logs, "", 0)}
			handler := logRequests(preview.handler(""), log.New(io.Discard, "", 0))
			loadPage := func(status int, want string) string {
				t.Helper()
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
				body := rec.Body.String()
				if rec.Code != status || !strings.Contains(body, want) {
					t.Fatalf("expected %d page containing %q, got status %d", status, want, rec.Code)
				}
				url := regexp.MustCompile(`/_txtcv/reload\?version=[0-9]+`).FindString(body)
				if url == "" {
					t.Fatal("page has no reload URL")
				}
				return url
			}
			initial := loadPage(200, "Original Name")
			save(original)
			if loadPage(200, "Original Name") != initial || logs.Len() != 0 {
				t.Fatal("identical content triggered a reload")
			}
			ctx, cancel := context.WithCancel(t.Context())
			stopped := make(chan struct{})
			go func() {
				defer close(stopped)
				preview.watch(ctx)
			}()
			defer func() { cancel(); <-stopped }()
			waitForChange := func(url string, edit func()) {
				t.Helper()
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				req := httptest.NewRequestWithContext(ctx, "GET", url, nil)
				rec := httptest.NewRecorder()
				done := make(chan struct{})
				go func() {
					defer close(done)
					handler.ServeHTTP(rec, req)
				}()
				edit()
				<-done
				if rec.Header().Get("Content-Type") != "text/event-stream" || rec.Body.String() != "data: reload\n\n" {
					t.Fatal("browser did not receive a reload event")
				}
			}
			waitForChange(initial, func() { save("{") })
			broken := loadPage(http.StatusInternalServerError, "CV preview error")
			save(`{"basics":{"name":"Updated Name"}}`)
			updated := loadPage(http.StatusOK, "Updated Name")
			if updated == broken {
				t.Fatal("corrected page reused the error page version")
			}
			// The browser can connect after the edit has already been detected.
			waitForChange(broken, func() {})
			if got := strings.Count(logs.String(), fmt.Sprintf("%s changed, reloading preview", path)); got != 2 {
				t.Fatalf("expected two reload messages, got %q", logs.String())
			}
		})
	}
}
