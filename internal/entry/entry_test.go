package entry_test

import (
	"os"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arxdsilva/awesome-ai/internal/entry"
)

const (
	projectFile = "entries/projects/example-runner.yaml"
	skillFile   = "entries/skills/example-reports.yaml"
)

func example(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../testdata/example/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// set replaces the line of key with "key: value", drops it when value is "-",
// and appends it when the key is not there.
func set(doc, key, value string) string {
	var out []string
	found := false
	for _, l := range strings.Split(strings.TrimRight(doc, "\n"), "\n") {
		if strings.HasPrefix(l, key+":") {
			found = true
			if value == "-" {
				continue
			}
			l = key + ": " + value
		}
		out = append(out, l)
	}
	if !found && value != "-" {
		out = append(out, key+": "+value)
	}
	return strings.Join(out, "\n") + "\n"
}

func load(files map[string]string) ([]entry.Entry, []entry.Problem) {
	m := fstest.MapFS{}
	for k, v := range files {
		m[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return entry.Load(m)
}

func TestLoadExample(t *testing.T) {
	got, problems := entry.Load(os.DirFS("../../testdata/example"))
	if len(problems) != 0 || len(got) != 2 {
		t.Fatalf("entries %d, problems %v", len(got), problems)
	}
	if got[0].Slug != "example-runner" || got[0].Type != entry.Project || got[1].Type != entry.Skill {
		t.Fatalf("order or path fields: %+v", got)
	}
}

func TestLoadRefuses(t *testing.T) {
	p, s := projectFile, skillFile
	long := strings.Repeat("x", 301)
	type edit struct{ file, key, value, field string }
	cases := []edit{
		{p, "name", "-", "name"}, {p, "name", `""`, "name"}, {p, "name", long[:61], "name"},
		{p, "name", `"a\nb"`, "name"}, {p, "name", "[a]", "name"}, {p, "name", "", "name"},
		{p, "category", "engineering", "category"}, {p, "category", "-", "category"},
		{s, "category", "models", "category"},
		{p, "url", "-", "url"}, {p, "url", "ftp://example.com", "url"}, {p, "url", "https:///x", "url"},
		{p, "url", "https://u:p@example.com", "url"}, {p, "url", `"https://example.com/a b"`, "url"},
		{p, "url", `"https://example.com/<x>"`, "url"}, {p, "url", "\"https://example.com/`\"", "url"},
		{p, "repo", "example.com/x", "repo"}, {p, "repo", "https://github.com/example/runner/tree/main", "repo"},
		{s, "repo", "-", "repo"},
		{p, "repo", "https://github.com/../user", "repo"}, {p, "repo", "https://github.com/example/.", "repo"},
		{p, "repo", "https://github.com/%2e%2e/user", "repo"}, {p, "repo", "https://gitlab.com/a/../b", "repo"},
		{p, "name", `"a\u202Eb"`, "name"}, {p, "summary", `"a\u2066b"`, "summary"}, {s, "install", `"a\u200Fb"`, "install"},
		{s, "license_note", `"a\u061Cb"`, "license_note"}, {s, "agents", `["a\u202Ab"]`, "agents"},
		{p, "path", "a", "path"}, {s, "path", "/a", "path"}, {s, "path", "a/../b", "path"}, {s, "path", "..", "path"}, {s, "path", "a//b", "path"},
		{p, "summary", "-", "summary"}, {p, "summary", long[:161], "summary"},
		{p, "audience", "-", "audience"}, {p, "audience", "[]", "audience"}, {p, "audience", "[cooks]", "audience"},
		{p, "audience", "[developer, developer]", "audience"}, {p, "audience", "[everyone, developer]", "audience"},
		{p, "audience", "developer", "audience"},
		{s, "license", "-", "license"}, {p, "license", "Apache2", "license"}, {p, "license", "MIT and Apache-2.0", "license"},
		{p, "license", "apache-2.0", "license"},
		{p, "license", "custom", "license_note"}, {s, "license_note", "-", "license_note"},
		{p, "license_note", long[:121], "license_note"},
		{p, "license_file", "LICENSE", "license_file"}, {s, "license_file", "../LICENSE", "license_file"},
		{p, "open_source", "-", "open_source"}, {p, "open_source", "yes please", "open_source"},
		{p, "license", "-", "open_source"}, {s, "open_source", "true", "open_source"},
		{p, "pricing", "cheap", "pricing"}, {p, "pricing", "-", "pricing"}, {s, "pricing", "free", "pricing"},
		{p, "status", "loved", "status"}, {p, "status", "-", "status"},
		{p, "verdict", "Good.", "verdict"},
		{p, "reviewed_at", "-", "reviewed_at"}, {p, "reviewed_at", "2026-02-30", "reviewed_at"}, {p, "reviewed_at", "25/12/2026", "reviewed_at"},
		{p, "last_commit", "-", "last_commit"}, {p, "last_commit", "soon", "last_commit"},
		{p, "repo", "-", "last_commit"}, {p, "repo", "-", "reviewed_commit"},
		{p, "reviewed_commit", "0A1B2C3D4E5F", "reviewed_commit"}, {p, "reviewed_commit", "abc", "reviewed_commit"},
		{s, "reviewed_commit", "-", "reviewed_commit"}, {s, "last_commit", "-", "last_commit"},
		{p, "agents", "[Codex]", "agents"}, {s, "agents", "-", "agents"}, {s, "agents", "[]", "agents"},
		{s, "agents", "[Codex, Codex]", "agents"}, {s, "agents", "[" + long[:41] + "]", "agents"}, {s, "agents", `[""]`, "agents"},
		{p, "install", "x", "install"}, {s, "install", "-", "install"}, {s, "install", long, "install"}, {s, "install", `"a\tb"`, "install"},
		{p, "runs_scripts", "true", "runs_scripts"}, {s, "runs_scripts", "-", "runs_scripts"}, {s, "runs_scripts", `"true"`, "runs_scripts"},
		{p, "affiliated", "maybe", "affiliated"},
		{p, "colour", "red", "colour"},
	}
	for _, c := range cases {
		t.Run(c.field+"="+c.value+" "+c.key, func(t *testing.T) {
			_, problems := load(map[string]string{c.file: set(example(t, c.file), c.key, c.value)})
			for _, pr := range problems {
				if pr.File == c.file && pr.Field == c.field {
					return
				}
			}
			t.Fatalf("no problem on %s %s: %v", c.file, c.field, problems)
		})
	}
}

func TestLoadAccepts(t *testing.T) {
	for _, lic := range []string{"PostgreSQL", "Elastic-2.0", "GPL-3.0", "AGPL-3.0", "CC-BY-SA-4.0", "MPL-2.0", "MIT AND Apache-2.0", "MIT OR Apache-2.0"} {
		if _, pr := load(map[string]string{projectFile: set(example(t, projectFile), "license", lic)}); len(pr) != 0 {
			t.Errorf("%s: %v", lic, pr)
		}
	}
	closed := set(set(set(set(set(example(t, projectFile), "license", "-"), "open_source", "false"), "repo", "-"), "last_commit", "-"), "reviewed_commit", "-")
	closed = set(closed, "status", "using")
	closed = set(closed, "verdict", "Good.")
	if _, pr := load(map[string]string{projectFile: closed}); len(pr) != 0 {
		t.Errorf("closed source: %v", pr)
	}
}

func TestLoadKeepsDigits(t *testing.T) {
	for _, commit := range []string{"012345678901", "1234567e8901"} {
		got, pr := load(map[string]string{projectFile: set(example(t, projectFile), "reviewed_commit", commit)})
		if len(pr) != 0 || got[0].ReviewedCommit != commit || got[0].ReviewedAt != "2026-12-25" {
			t.Errorf("%s: %+v %v", commit, got, pr)
		}
	}
}

func TestLoadReportsEverything(t *testing.T) {
	doc := example(t, projectFile)
	got, pr := load(map[string]string{
		"entries/projects/b.yaml":                               set(set(doc, "pricing", "cheap"), "status", "x"),
		"entries/projects/a.yaml":                               "name: [\n",
		"entries/projects/c.yaml":                               doc + "---\nname: two\n",
		"entries/projects/d.yaml":                               doc + "name: again\n",
		"entries/projects/e.yaml":                               "- a\n",
		"entries/projects/f.yaml":                               "",
		"entries/projects/Bad_.yaml":                            doc,
		"entries/projects/notes.txt":                            "x",
		"entries/projects/sub/x.yaml":                           doc,
		"entries/other/x.yaml":                                  doc,
		"entries/README.md":                                     "x",
		"entries/projects/ok-1.yaml":                            set(doc, "url", "https://one.example.com"),
		"entries/projects/ok-2.yaml":                            set(doc, "url", "https://one.example.com"),
		"entries/skills/a-skill.yaml":                           set(example(t, skillFile), "url", "https://one.example.com"),
		"entries/projects/" + strings.Repeat("a", 61) + ".yaml": doc,
	})
	var lines []string
	for _, p := range pr {
		lines = append(lines, p.String())
	}
	all := strings.Join(lines, "\n")
	for _, want := range []string{
		"entries/projects/a.yaml: yaml: ", "line ", "entries/projects/b.yaml: pricing: ", "entries/projects/b.yaml: status: ",
		"entries/projects/c.yaml: yaml: ", "entries/projects/d.yaml: name: ", "entries/projects/e.yaml: yaml: ",
		"entries/projects/f.yaml: yaml: ", "entries/projects/Bad_.yaml: ", "entries/projects/notes.txt: ",
		"entries/projects/sub: ", "entries/other: ", "entries/README.md: ", "entries/projects/ok-2.yaml: url: ",
		"aaaa.yaml: ",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in:\n%s", want, all)
		}
	}
	if strings.Contains(all, "a-skill.yaml") {
		t.Errorf("url is unique per type only:\n%s", all)
	}
	if !sort.SliceIsSorted(pr, func(i, j int) bool {
		return pr[i].File < pr[j].File || pr[i].File == pr[j].File && pr[i].Field < pr[j].Field
	}) {
		t.Errorf("not sorted:\n%s", all)
	}
	if len(got) == 0 {
		t.Error("good entries are still returned")
	}
}

func TestLoadOrder(t *testing.T) {
	doc := example(t, projectFile)
	mk := func(name, cat, u string) string {
		return set(set(set(doc, "name", name), "category", cat), "url", u)
	}
	got, pr := load(map[string]string{
		"entries/projects/z.yaml":  mk("beta", "models", "https://z.example.com"),
		"entries/projects/y.yaml":  mk("Alpha", "inference", "https://y.example.com"),
		"entries/projects/x.yaml":  mk("Gamma", "models", "https://x.example.com"),
		"entries/projects/w2.yaml": mk("Same", "evals", "https://w2.example.com"),
		"entries/projects/w1.yaml": mk("same", "evals", "https://w1.example.com"),
	})
	var slugs []string
	for _, e := range got {
		slugs = append(slugs, e.Slug)
	}
	if len(pr) != 0 || strings.Join(slugs, ",") != "z,x,y,w1,w2" {
		t.Fatalf("%v %v", slugs, pr)
	}
}

func TestLoadNoEntries(t *testing.T) {
	_, pr := load(map[string]string{"README.md": "x"})
	if len(pr) != 1 || pr[0].File != "entries" {
		t.Fatalf("%v", pr)
	}
}

func TestLists(t *testing.T) {
	if len(entry.Categories()) != 20 || len(entry.Audiences()) != 5 {
		t.Fatal("wrong list sizes")
	}
}
