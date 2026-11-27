package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/adrg/frontmatter"
	"github.com/goccy/go-yaml"
	"github.com/urfave/cli/v3"
)

var jobStatuses = []string{
	"saved",
	"applied",
	"interviewing",
	"offer",
	"accepted",
	"rejected",
	"withdrawn",
}

var slugSeparator = regexp.MustCompile(`[^\p{L}\p{N}]+`)

type application struct {
	Company    string `yaml:"company"`
	Role       string `yaml:"role"`
	Status     string `yaml:"status"`
	CompanyURL string `yaml:"company_url,omitempty"`
	PostingURL string `yaml:"posting_url,omitempty"`
	Salary     string `yaml:"salary,omitempty"`
}

type jobEntry struct {
	application
	ID string
}

func (app application) validate() error {
	if strings.TrimSpace(app.Company) == "" || strings.TrimSpace(app.Role) == "" {
		return errors.New("company and role are required")
	}

	if !slices.Contains(jobStatuses, app.Status) {
		return fmt.Errorf(
			"invalid status %q (choose from %s)",
			app.Status,
			strings.Join(jobStatuses, ", "),
		)
	}

	return nil
}

func readApplication(path string) (application, []byte, error) {
	app := application{Status: "saved"}

	file, err := os.Open(path)
	if err != nil {
		return app, nil, err
	}
	defer file.Close()

	format := frontmatter.NewFormat("---", "---", yaml.Unmarshal)
	notes, err := frontmatter.MustParse(file, &app, format)
	if err != nil {
		return app, nil, fmt.Errorf("parse YAML frontmatter: %w", err)
	}

	return app, notes, app.validate()
}

func jobsCommand() *cli.Command {
	return &cli.Command{
		Name:   "jobs",
		Usage:  "list and manage applications in ./jobs",
		Action: listJobs,
		Commands: []*cli.Command{
			{
				Name:      "show",
				ArgsUsage: "<id>",
				Usage:     "print an application and its Markdown notes",
				Action:    showJob,
			},
			{
				Name:   "list",
				Usage:  "list applications from ./jobs",
				Action: listJobs,
			},
			{
				Name:  "add",
				Usage: "create an application in ./jobs",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "company", Required: true},
					&cli.StringFlag{Name: "role", Required: true},
					&cli.StringFlag{
						Name:  "status",
						Value: "saved",
						Usage: strings.Join(jobStatuses, ", "),
					},
					&cli.StringFlag{Name: "company-url"},
					&cli.StringFlag{Name: "posting-url"},
					&cli.StringFlag{Name: "salary"},
				},
				Action: addJob,
			},
		},
	}
}

func addJob(_ context.Context, cmd *cli.Command) error {
	app := application{
		Company:    cmd.String("company"),
		Role:       cmd.String("role"),
		Status:     cmd.String("status"),
		CompanyURL: cmd.String("company-url"),
		PostingURL: cmd.String("posting-url"),
		Salary:     cmd.String("salary"),
	}

	if err := app.validate(); err != nil {
		return err
	}

	slug := strings.Trim(
		slugSeparator.ReplaceAllString(strings.ToLower(app.Company+"-"+app.Role), "-"), "-",
	)
	if slug == "" {
		return errors.New("company or role must contain a letter or number to generate a filename")
	}

	header, err := yaml.Marshal(app)
	if err != nil {
		return err
	}

	if err := os.MkdirAll("jobs", 0755); err != nil {
		return err
	}

	path := filepath.Join("jobs", slug+".md")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	_, writeErr := fmt.Fprintf(f, "---\n%s---\n\n## Notes\n", header)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}

	_, err = fmt.Fprintln(cmd.Root().Writer, path)

	return err
}

func showJob(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return errors.New("usage: txtcv jobs show <id>")
	}

	path, err := applicationPath("jobs", cmd.Args().First())
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	_, err = cmd.Root().Writer.Write(data)
	return err
}

func applicationPath(dir, id string) (string, error) {
	name := id + ".md"
	if id == "" || id == "." || id == ".." || !filepath.IsLocal(name) || filepath.Base(name) != name {
		return "", fmt.Errorf("invalid application ID %q", id)
	}

	path := filepath.Join(dir, name)

	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("application %q not found in ./jobs", id)
	}

	if err != nil {
		return "", err
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular application file", path)
	}

	return path, nil
}

func discoverJobs(dir string) ([]jobEntry, []error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, []error{err}
	}
	var jobs []jobEntry
	var problems []error
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || filepath.Ext(name) != ".md" {
			continue
		}
		path := filepath.Join(dir, name)
		app, _, err := readApplication(path)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", path, err))
			continue
		}
		jobs = append(jobs, jobEntry{application: app, ID: strings.TrimSuffix(name, ".md")})
	}
	return jobs, problems
}

func listJobs(_ context.Context, cmd *cli.Command) error {
	jobs, problems := discoverJobs("jobs")
	table := tabwriter.NewWriter(cmd.Root().Writer, 0, 4, 2, ' ', 0)
	if len(jobs) > 0 {
		fmt.Fprintln(table, "ID\tCOMPANY\tROLE\tSTATUS")
	}
	for _, job := range jobs {
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", job.ID, job.Company, job.Role, job.Status)
	}
	if len(jobs) == 0 && len(problems) == 0 {
		fmt.Fprintln(table, "No applications in ./jobs.")
	}

	return errors.Join(append(problems, table.Flush())...)
}
