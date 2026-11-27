package commands

import (
	"io"
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJobsPreview(t *testing.T) {
	dir := t.TempDir()
	cv := filepath.Join(dir, "cv.json")
	if err := os.WriteFile(cv, []byte(`{"basics":{"name":"Ada"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	p := &livePreview{path: cv, logger: log.New(io.Discard, "", 0)}
	handler := p.handler("creative")
	get := func(path string, status int, contains ...string) string {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		body := rec.Body.String()
		if rec.Code != status {
			t.Fatalf("%s status = %d, want %d", path, rec.Code, status)
		}
		for _, part := range contains {
			if !strings.Contains(body, part) {
				t.Errorf("%s missing %q", path, part)
			}
		}
		return body
	}
	cvPage := get("/", 200, `href="/jobs"`, `aria-label="Preview" hidden`, `href="/_txtcv/navigation.css" media="screen"`)
	original, err := p.refresh().render(cv, "creative")
	if err != nil {
		t.Fatal(err)
	}
	// The entire CV sheet and the embedded page-size, pagination and theme CSS
	// must reach the browser exactly as produced by the standalone renderer.
	for _, bounds := range [][2]string{{"<style>", "</style>"}, {"<main>", "</main>"}} {
		_, after, ok := strings.Cut(string(original), bounds[0])
		part, _, found := strings.Cut(after, bounds[1])
		if !ok || !found || !strings.Contains(cvPage, bounds[0]+part+bounds[1]) {
			t.Fatalf("served CV differs inside %s", bounds[0])
		}
	}
	get("/_txtcv/navigation.css", 200, "@media screen", ".preview-nav[hidden]")
	get("/jobs", 200, "No applications yet", "txtcv jobs add")
	jobDir := filepath.Join(dir, "jobs")
	if err := os.Mkdir(jobDir, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(jobDir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const header = "---\ncompany: Acme\nrole: Engineer\nsalary: EUR 90k\nposting_url: https://example.com/open\n---\n"
	write("Acme #1.md", header+"## Interview\n\n- **Follow up**\n\n<script>alert(1)</script>")
	write("broken.md", "missing frontmatter")
	get("/jobs", 200, `href="/jobs/Acme%20%231"`, "Engineer", "saved", "broken.md")
	body := get("/jobs/Acme%20%231", 200, "EUR 90k", "https://example.com/open", "<h2>Interview</h2>", "<strong>Follow up</strong>", "jobs/Acme #1.md")
	if strings.Contains(body, "<script>") {
		t.Fatal("raw HTML in Markdown was rendered")
	}
	write("Acme #1.md", header+"Updated notes")
	get("/jobs/Acme%20%231", 200, "Updated notes")
	get("/jobs/broken", 422, "broken.md")
	get("/jobs/missing", 404)
	get("/jobs/..%2Fcv", 404)
}
