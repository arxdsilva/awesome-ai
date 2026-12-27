// Package scripts_test checks the workflows and the script they call.
package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type workflow struct {
	On          map[string]any    `yaml:"on"`
	Permissions map[string]string `yaml:"permissions"`
	Concurrency any               `yaml:"concurrency"`
	Jobs        map[string]struct {
		Timeout     int `yaml:"timeout-minutes"`
		Permissions any `yaml:"permissions"`
		Steps       []struct {
			Uses string `yaml:"uses"`
			Run  string `yaml:"run"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func read(t *testing.T, name string) (workflow, string) {
	t.Helper()
	b, err := os.ReadFile("../.github/workflows/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var w workflow
	if err := yaml.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	var runs []string
	pin := regexp.MustCompile(`^actions/(checkout|setup-go)@[0-9a-f]{40}$`)
	for _, j := range w.Jobs {
		if j.Permissions != nil {
			t.Error("a job widens or changes permissions")
		}
		for _, s := range j.Steps {
			if s.Uses != "" && !pin.MatchString(s.Uses) {
				t.Errorf("not pinned: %s", s.Uses)
			}
			runs = append(runs, s.Run)
		}
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Contains(l, "uses:") && !regexp.MustCompile(`# v\d+\.\d+\.\d+$`).MatchString(l) {
			t.Errorf("no version comment: %s", l)
		}
	}
	return w, strings.Join(runs, "\n")
}

func keys(m map[string]any) string {
	var out []string
	for _, k := range []string{"schedule", "workflow_dispatch", "push", "pull_request"} {
		if _, ok := m[k]; ok {
			out = append(out, k)
		}
	}
	if len(out) != len(m) {
		return "unexpected trigger"
	}
	return strings.Join(out, " ")
}

func TestCheckWorkflow(t *testing.T) {
	w, runs := read(t, "check.yml")
	if keys(w.On) != "schedule workflow_dispatch" {
		t.Error(w.On)
	}
	s, ok := w.On["schedule"].([]any)
	if !ok || len(s) != 1 || !regexp.MustCompile(`^\d+ \d+ \* \* [0-6]$`).MatchString(s[0].(map[string]any)["cron"].(string)) {
		t.Error("not a weekly cron:", w.On["schedule"])
	}
	if !reflect.DeepEqual(w.Permissions, map[string]string{"contents": "read", "issues": "write"}) {
		t.Error(w.Permissions)
	}
	if w.Concurrency == nil || len(w.Jobs) != 1 {
		t.Error("concurrency or jobs")
	}
	for _, j := range w.Jobs {
		if j.Timeout != 15 {
			t.Error("timeout", j.Timeout)
		}
	}
	for _, want := range []string{`check -out report.md >> "$GITHUB_OUTPUT"`, `scripts/report-issue.sh report.md "$FINDINGS"`} {
		if !strings.Contains(runs, want) {
			t.Error("missing", want)
		}
	}
}

func TestTestWorkflow(t *testing.T) {
	w, runs := read(t, "test.yml")
	if keys(w.On) != "push pull_request" {
		t.Error(w.On)
	}
	if !reflect.DeepEqual(w.Permissions, map[string]string{"contents": "read"}) {
		t.Error(w.Permissions)
	}
	for _, want := range []string{"go vet ./...", "go test -race -cover ./...", "generate -check"} {
		if !strings.Contains(runs, want) {
			t.Error("missing", want)
		}
	}
}

const fakeGH = `#!/bin/sh
echo "$@" >> "$GH_LOG"
if [ "$2" = list ]; then
  [ -n "$GH_FAIL" ] && exit 1
  echo "$GH_ISSUES"
fi
`

func TestReportIssue(t *testing.T) {
	open := `[{"number":3,"title":"Weekly entry check (old)"},{"number":7,"title":"Weekly entry check"}]`
	list := "issue list --app github-actions --state open --limit 100 --json number,title\n"
	cases := []struct {
		name, issues, findings, want string
		fail                         bool
	}{
		{"edits", open, "2", list + "issue edit 7 --body-file report.md\n", false},
		{"edits with no findings", open, "0", list + "issue edit 7 --body-file report.md\n", false},
		{"creates", `[{"number":3,"title":"Other"}]`, "2", list + "issue create --title Weekly entry check --body-file report.md\n", false},
		{"does nothing", "[]", "0", list, false},
		{"bad count", "[]", "", "", true},
		{"list fails", "[]", "2", list, true},
	}
	script, err := filepath.Abs("report-issue.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fakeGH), 0o755); err != nil {
				t.Fatal(err)
			}
			log := filepath.Join(dir, "log")
			cmd := exec.Command(script, "report.md", c.findings)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "GH_LOG="+log, "GH_ISSUES="+c.issues)
			if c.name == "list fails" {
				cmd.Env = append(cmd.Env, "GH_FAIL=1")
			}
			out, err := cmd.CombinedOutput()
			if (err != nil) != c.fail {
				t.Fatal(err, string(out))
			}
			got, _ := os.ReadFile(log)
			if string(got) != c.want {
				t.Errorf("gh calls:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}
