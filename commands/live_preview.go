package commands

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/txtcv/txtcv/cv"
	"github.com/txtcv/txtcv/render"
)

type livePreview struct {
	path   string
	logger *log.Logger

	mu      sync.Mutex
	file    previewFile
	changed chan struct{}
}

type previewFile struct {
	content   []byte
	readError string
	version   uint64
}

// Read by path so editor saves that replace the file are picked up too.
func (p *livePreview) refresh() previewFile {
	p.mu.Lock()
	defer p.mu.Unlock()
	content, err := os.ReadFile(p.path)
	var readError string
	if err != nil {
		readError = err.Error()
	}
	if p.changed != nil {
		if readError == p.file.readError && bytes.Equal(content, p.file.content) {
			return p.file
		}
		p.logger.Printf("%s changed, reloading preview", p.path)
		close(p.changed)
	}
	p.file = previewFile{content: content, readError: readError, version: p.file.version + 1}
	p.changed = make(chan struct{})
	return p.file
}

func (p *livePreview) watch(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.refresh()
		}
	}
}

func (p *livePreview) handler(theme string) http.Handler {
	mux := http.NewServeMux()
	registerJobsPreview(mux, filepath.Join(filepath.Dir(p.path), "jobs"))
	mux.HandleFunc("GET /_txtcv/reload", p.reload)
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		file := p.refresh()
		markup, err := file.render(p.path, theme)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			markup = []byte("<!doctype html><head><title>CV preview error</title></head><body><pre>" + html.EscapeString(err.Error()) + "</pre></body>")
		}
		script := fmt.Sprintf(`<script>
const changes = new EventSource("/_txtcv/reload?version=%d");
changes.onmessage = () => { changes.close(); location.reload(); };
</script>`, file.version)
		// The navigation is hidden by default. Only the screen stylesheet reveals it.
		markup = bytes.Replace(markup, []byte("</head>"), []byte(`<link rel="stylesheet" href="/_txtcv/navigation.css" media="screen"></head>`), 1)
		var body bytes.Buffer
		body.WriteString("<body>")
		if err := jobsTemplate.ExecuteTemplate(&body, "navigation", "CV"); err != nil {
			p.logger.Printf("render preview navigation: %v", err)
		}
		markup = bytes.Replace(markup, []byte("<body>"), body.Bytes(), 1)
		end := bytes.LastIndex(markup, []byte("</body>"))
		if end < 0 {
			end = len(markup)
		}
		w.Write(markup[:end])
		fmt.Fprint(w, script)
		w.Write(markup[end:])
	})
	return mux
}

func (f previewFile) render(path, theme string) ([]byte, error) {
	if f.readError != "" {
		return nil, fmt.Errorf("load %s: %s", path, f.readError)
	}
	doc, err := cv.Parse(path, f.content)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	return render.HTML(render.Params{CV: doc, Theme: theme})
}

func (p *livePreview) reload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	if err := http.NewResponseController(w).Flush(); err != nil {
		return
	}
	p.mu.Lock()
	version, changed := p.file.version, p.changed
	p.mu.Unlock()
	if r.URL.Query().Get("version") == strconv.FormatUint(version, 10) {
		select {
		case <-changed:
		case <-r.Context().Done():
			return
		}
	}
	fmt.Fprint(w, "data: reload\n\n")
}
