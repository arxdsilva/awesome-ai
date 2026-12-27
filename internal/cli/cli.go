// Package cli runs the awesome command: validate, generate and check.
package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/arxdsilva/awesome-ai/internal/check"
	"github.com/arxdsilva/awesome-ai/internal/entry"
	"github.com/arxdsilva/awesome-ai/internal/render"
)

// Exit codes.
const (
	exitOK = iota
	exitFailed
	exitUsage
)

// minPerCategory is how many entries the site needs to show a category.
const minPerCategory = 3

const usage = "usage: awesome validate|generate|check [-root dir]; generate takes -check, check takes -out file"

// checkOptions gives the client, API and clock of a real check. Tests replace
// it; no flag or environment variable reaches it.
var checkOptions = func() check.Options {
	return check.Options{
		Client:  check.NewClient(),
		APIBase: "https://api.github.com",
		Now:     time.Now(),
		Workers: check.DefaultWorkers,
		Timeout: check.DefaultTimeout,
	}
}

// Run runs one command and returns its exit code: 0 fine, 1 invalid entries,
// stale files or an I/O error, 2 wrong usage.
func Run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		say(stderr, usage)
		return exitUsage
	}
	cmd := args[0]
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "the repository root")
	var onlyCheck bool
	var out string
	switch cmd {
	case "validate":
	case "generate":
		flags.BoolVar(&onlyCheck, "check", false, "write nothing; fail when a file is out of date")
	case "check":
		flags.StringVar(&out, "out", "", "write the report to this file")
	default:
		say(stderr, usage)
		return exitUsage
	}
	if err := flags.Parse(args[1:]); err != nil {
		return exitUsage
	}
	if flags.NArg() > 0 {
		say(stderr, usage)
		return exitUsage
	}

	entries, problems := entry.Load(os.DirFS(*root))
	if len(problems) > 0 {
		for _, p := range problems {
			say(stderr, p.String())
		}
		return exitFailed
	}
	var err error
	switch cmd {
	case "validate":
		summary(stdout, entries)
	case "generate":
		err = generate(*root, entries, onlyCheck)
	case "check":
		err = runCheck(ctx, entries, getenv("GITHUB_TOKEN"), out, stdout)
	}
	if err != nil {
		say(stderr, "awesome: "+err.Error())
		return exitFailed
	}
	return exitOK
}

// say writes a line. A failed write to the terminal has nowhere to be reported.
func say(w io.Writer, line string) { _, _ = fmt.Fprintln(w, line) }

func summary(w io.Writer, entries []entry.Entry) {
	types, statuses, groups := map[string]int{}, map[string]int{}, map[string]int{}
	verdicts := 0
	for _, e := range entries {
		types[e.Type]++
		statuses[e.Status]++
		groups[e.Type+"/"+e.Category]++
		if e.Verdict != "" {
			verdicts++
		}
	}
	say(w, fmt.Sprintf("%d projects, %d skills: %d listed, %d tested, %d using, %d verdicts",
		types[entry.Project], types[entry.Skill], statuses[entry.StatusListed], statuses[entry.StatusTested],
		statuses[entry.StatusUsing], verdicts))
	for _, c := range entry.Categories() {
		if n := groups[c.Type+"/"+c.Slug]; n < minPerCategory {
			say(w, fmt.Sprintf("note: %s category %s has %d entries; the site hides it below %d", c.Type, c.Slug, n, minPerCategory))
		}
	}
}

// generate writes directory.json and README.md, or with onlyCheck reports
// which of them differ from what it would write.
func generate(root string, entries []entry.Entry, onlyCheck bool) error {
	data, err := render.JSON(entries)
	if err != nil {
		return err
	}
	var stale []error
	for _, f := range []struct {
		name string
		body []byte
	}{{"directory.json", data}, {"README.md", render.Readme(entries)}} {
		path := filepath.Join(root, f.name)
		if !onlyCheck {
			if err := os.WriteFile(path, f.body, 0o644); err != nil {
				return err
			}
			continue
		}
		old, err := os.ReadFile(path)
		switch {
		case err != nil && !errors.Is(err, os.ErrNotExist):
			return err
		case err != nil || !bytes.Equal(old, f.body):
			stale = append(stale, fmt.Errorf("%s is out of date: run awesome generate", f.name))
		}
	}
	return errors.Join(stale...)
}

func runCheck(ctx context.Context, entries []entry.Entry, token, out string, stdout io.Writer) error {
	o := checkOptions()
	o.Token = token
	report := check.Run(ctx, entries, o)
	// A stopped run must not replace last week's report with a partial one.
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("check stopped: %w", err)
	}
	if out == "" {
		_, err := io.WriteString(stdout, report.Markdown())
		return err
	}
	if err := os.WriteFile(out, []byte(report.Markdown()), 0o644); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stdout, "findings=%d\n", report.Findings())
	return err
}
