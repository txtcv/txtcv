package commands

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/urfave/cli/v3"
)

func TestLogRequests(t *testing.T) {
	for _, status := range []int{200, 404, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var output bytes.Buffer
			handler := logRequests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if status != http.StatusOK {
					w.WriteHeader(status)
				}
				fmt.Fprint(w, "preview")
			}), log.New(&output, "", 0))

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest("GET", "/cv%20preview?private=value", nil))
			if rec.Code != status || rec.Body.String() != "preview" {
				t.Fatalf("response = %d %q", rec.Code, rec.Body.String())
			}
			prefix := fmt.Sprintf("GET /cv%%20preview %d ", status)
			elapsed, ok := strings.CutPrefix(strings.TrimSuffix(output.String(), "\n"), prefix)
			if _, err := time.ParseDuration(elapsed); !ok || err != nil {
				t.Errorf("unexpected request log %q", output.String())
			}
		})
	}
}

// An implicit CLI default would mask the theme stored in the CV.
func TestServeThemeFlag(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"use CV metadata", nil, ""},
		{"override CV metadata", []string{"--theme", "creative"}, "creative"},
		{"override with default", []string{"--theme", "default"}, "default"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := serveCommand()
			cmd.Action = func(_ context.Context, cmd *cli.Command) error {
				if got := cmd.String("theme"); got != tc.want {
					t.Errorf("theme override = %q, want %q", got, tc.want)
				}
				return nil
			}
			if err := cmd.Run(context.Background(), append([]string{"serve"}, tc.args...)); err != nil {
				t.Fatal(err)
			}
		})
	}
}
