package commands

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"net/url"

	"github.com/yuin/goldmark"
)

//go:embed templates/*.html
var previewTemplates embed.FS

//go:embed templates/navigation.css
var navigationCSS string

var jobsTemplate = template.Must(template.New("jobs.html").Funcs(template.FuncMap{
	"jobURL": func(id string) string { return "/jobs/" + url.PathEscape(id) },
}).ParseFS(previewTemplates, "templates/*.html"))

type jobsPage struct {
	Jobs     []jobEntry
	Job      *jobEntry
	Notes    template.HTML
	Problems []error
}

func registerJobsPreview(mux *http.ServeMux, dir string) {
	mux.HandleFunc("GET /_txtcv/navigation.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Write([]byte(navigationCSS))
	})
	mux.HandleFunc("GET /jobs", func(w http.ResponseWriter, r *http.Request) {
		jobs, problems := discoverJobs(dir)
		writeJobsPage(w, http.StatusOK, jobsPage{Jobs: jobs, Problems: problems})
	})
	mux.HandleFunc("GET /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		path, err := applicationPath(dir, id)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		app, body, err := readApplication(path)
		if err != nil {
			writeJobsPage(w, http.StatusUnprocessableEntity, jobsPage{Problems: []error{fmt.Errorf("%s: %w", path, err)}})
			return
		}
		var notes bytes.Buffer
		if err := goldmark.Convert(body, &notes); err != nil {
			http.Error(w, "Unable to render application notes", http.StatusInternalServerError)
			return
		}
		// Goldmark's default renderer suppresses raw HTML and dangerous links.
		writeJobsPage(w, http.StatusOK, jobsPage{Job: &jobEntry{application: app, ID: id}, Notes: template.HTML(notes.String())})
	})
}

func writeJobsPage(w http.ResponseWriter, status int, page jobsPage) {
	var output bytes.Buffer
	if err := jobsTemplate.Execute(&output, page); err != nil {
		http.Error(w, "Unable to render applications", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self' 'unsafe-inline'; img-src data:")
	w.WriteHeader(status)
	w.Write(output.Bytes())
}
