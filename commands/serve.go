package commands

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/urfave/cli/v3"
)

func serveCommand() *cli.Command {
	return &cli.Command{
		Name:  "serve",
		Usage: "preview the CV in a local web browser (reads cv.yaml or cv.json from the current directory)",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:  "port",
				Usage: "port for the local HTTP server",
				Value: 9090,
			},
			&cli.StringFlag{
				Name:  "theme",
				Usage: "override meta.txtcv.theme (default: default)",
			},
		},
		Action: serveAction,
	}
}

func serveAction(ctx context.Context, cmd *cli.Command) error {
	out := cmd.Root().Writer
	if out == nil {
		out = os.Stdout
	}

	port := cmd.Int("port")
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid --port %d: want 1-65535", port)
	}
	theme := cmd.String("theme")

	path, err := findCVFile()
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return fmt.Errorf("listen on port %d: %w", port, err)
	}

	themeSource := theme
	if themeSource == "" {
		themeSource = "meta.txtcv.theme or default"
	}
	fmt.Fprintf(out, "Serving %s (theme: %s)\n", path, themeSource)
	fmt.Fprintf(out, "Open http://localhost:%d — press Ctrl+C to stop\n", port)
	logOut := cmd.Root().ErrWriter
	if logOut == nil {
		logOut = os.Stderr
	}
	logger := log.New(logOut, "", log.LstdFlags)
	preview := &livePreview{path: path, logger: logger}
	preview.refresh()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go preview.watch(ctx)
	return http.Serve(ln, logRequests(preview.handler(theme), logger))
}

func logRequests(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		response := &previewResponseWriter{ResponseWriter: w}
		next.ServeHTTP(response, r)
		status := response.status
		if status == 0 {
			status = http.StatusOK
		}
		logger.Printf("%s %s %d %s", r.Method, r.URL.EscapedPath(), status, time.Since(start))
	})
}

type previewResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *previewResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *previewResponseWriter) WriteHeader(status int) {
	if w.status == 0 && status >= 200 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *previewResponseWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

// findCVFile locates the CV in the current directory, preferring cv.yaml.
func findCVFile() (string, error) {
	for _, name := range []string{"cv.yaml", "cv.json"} {
		if _, err := os.Stat(name); err == nil {
			return name, nil
		}
	}
	return "", fmt.Errorf("no cv.yaml or cv.json found in the current directory; run `txtcv init` to create one")
}
