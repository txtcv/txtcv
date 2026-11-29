# txtcv

txtcv is a CLI-first plaintext CV builder for software developers.

## 🍺 Install with Homebrew

Install the tagged release on macOS or Linux:

```sh
brew install txtcv/tap/txtcv
```

For the latest commit on `main`, including before the first release:

```sh
brew install --HEAD txtcv/tap/txtcv
brew upgrade --fetch-HEAD txtcv/tap/txtcv
```

Note that Homebrew builds from source and installs Go as a build dependency.

## 📦 Releases

Download the archive for your OS and architecture from [GitHub Releases]. Each release
includes SHA-256 checksums. With Go installed and repository access configured, you can
also install a specific release with `go install github.com/txtcv/txtcv@<tag>`.

Run `txtcv version` or `txtcv --version` to print the installed version.

## 🖨️ Preview and save as PDF

Create a CV and preview it in your browser:

```sh
txtcv init
txtcv validate
txtcv serve
```

`txtcv validate` checks `cv.yaml` (preferred) or `cv.json` in the current directory
against the bundled JSON Resume schema, entirely offline. To check another file, run
`txtcv validate path/to/resume.yaml` (also supports `.yml` and `.json`). Validation
prints a success message, or reports an error and exits with status 1 for an invalid,
malformed, or unreadable CV. Partial dates such as `2024`, `2024-06`, and `2024-06-15`
are supported.

Open http://localhost:9090 and edit your CV. Saving changes automatically reloads the
preview and prints a message in the terminal. To save a PDF, use your browser’s Print
command and choose **Save as PDF**.

Choose a theme in your CV (`default`, `minimal`, `code`, or `creative`):

```yaml
meta:
  txtcv:
    theme: code
```

`txtcv serve --theme creative` overrides the CV's theme. Without either setting, the
theme is `default`.

The preview includes print CSS with A4 paper, margins, and page-break rules. Check the
print preview, use 100% scale, and disable browser-added headers and footers. Enable
background graphics to preserve the page’s colors.

PDF creation happens locally in your browser, with no account, watermark, or export
limit. Built-in PDF export is deferred; txtcv does not launch or manage a browser.

## 💼 Job applications

With `txtcv serve` running, choose **Jobs** above the CV to browse local applications.
Select a role to view its status, salary, links, and rendered Markdown notes at
`/jobs/<slug>`. Refresh after editing a job file. The preview navigation is hidden when
printing the CV.

From your working directory, create an application and list the contents of `./jobs/`.

```sh
txtcv jobs add --company Acme --role "Software Engineer" --status applied
txtcv jobs
txtcv jobs show acme-software-engineer
```

`txtcv jobs list` is equivalent to `txtcv jobs`. Use an ID from the list with `jobs
show` to print the full Markdown file, including its frontmatter and notes.

The first command creates `jobs/acme-software-engineer.md`. You can also create a
Markdown file yourself. Its filename stem is its ID. Only `company` and `role` are
required. The list reads the files on each run, so editing a status takes effect
immediately. An omitted status defaults to `saved`. The allowed values are `saved`,
`applied`, `interviewing`, `offer`, `accepted`, `rejected`, and `withdrawn`.

```markdown
---
company: Acme
role: Software Engineer
status: applied
company_url: https://example.com
posting_url: https://example.com/careers/software-engineer
salary: EUR 80,000 – 95,000 per year
---

## Interview on 01.01.2026

- Ask about the team's release process.
```

[Github Releases]: https://github.com/txtcv/txtcv/releases
