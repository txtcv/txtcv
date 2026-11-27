package commands

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestJobCommands(t *testing.T) {
	t.Chdir(t.TempDir())
	var out bytes.Buffer
	run := func(args ...string) error {
		out.Reset()
		cmd := Root()
		cmd.Writer = &out
		return cmd.Run(t.Context(), append([]string{"txtcv"}, args...))
	}
	if err := run("jobs"); err != nil || !strings.Contains(out.String(), "No applications") {
		t.Fatalf("empty list: %q, %v", out.String(), err)
	}
	add := []string{"jobs", "add", "--company", "Acme", "--role", "Software Engineer", "--status", "applied"}
	if err := run(add...); err != nil {
		t.Fatal(err)
	}
	path := "jobs/acme-software-engineer.md"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	withNotes := append(data, []byte("\nInterview notes\n\n---\n- Follow up\n")...)
	if err := os.WriteFile(path, withNotes, 0644); err != nil {
		t.Fatal(err)
	}
	if err := run("jobs", "show", "acme-software-engineer"); err != nil || !bytes.Equal(out.Bytes(), withNotes) {
		t.Fatalf("show = %q, %v", out.String(), err)
	}
	for _, args := range [][]string{{}, {"missing"}, {"../outside"}, {"first", "second"}} {
		if err := run(append([]string{"jobs", "show"}, args...)...); err == nil {
			t.Errorf("show accepted %q", args)
		}
	}
	if err := run(add...); err == nil {
		t.Fatal("duplicate add succeeded")
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, withNotes) {
		t.Fatalf("duplicate add changed file: %v", err)
	}
	files := map[string]string{
		"jobs/manual.md":   "---\r\ncompany: Example\r\nrole: Developer\r\n---\r\nnotes\r\n---",
		"jobs/invalid.md":  "---\ncompany: X\nrole: Y\nstatus: unknown\n---",
		"jobs/broken.md":   "---\ncompany: unfinished",
		"jobs/ignored.txt": "ignored",
	}
	for path, data := range files {
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"jobs"}, {"jobs", "list"}} {
		err = run(args...)
		if err == nil || !strings.Contains(err.Error(), "jobs/invalid.md") || !strings.Contains(err.Error(), "jobs/broken.md") {
			t.Fatalf("list error: %v", err)
		}
		got := strings.Join(strings.Fields(out.String()), " ")
		want := "ID COMPANY ROLE STATUS acme-software-engineer Acme Software Engineer applied manual Example Developer saved"
		if got != want {
			t.Fatalf("list = %q, want %q", got, want)
		}
	}
}
