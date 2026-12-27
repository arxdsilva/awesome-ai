package render_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arxdsilva/awesome-ai/internal/entry"
	"github.com/arxdsilva/awesome-ai/internal/render"
)

func exampleEntries(t *testing.T) []entry.Entry {
	t.Helper()
	e, pr := entry.Load(os.DirFS("../../testdata/example"))
	if len(pr) != 0 {
		t.Fatal(pr)
	}
	return e
}

func TestJSONGolden(t *testing.T) {
	want, err := os.ReadFile("../../testdata/example/directory.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := render.JSON(exampleEntries(t))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got:\n%s", got)
	}
}

func TestJSONEmptyAndUnescaped(t *testing.T) {
	got, err := render.JSON(nil)
	if err != nil || !strings.Contains(string(got), `"entries": []`) {
		t.Fatalf("%v\n%s", err, got)
	}
	e := exampleEntries(t)
	e[0].Summary = "a <b> & c"
	got, err = render.JSON(e)
	if err != nil || !strings.Contains(string(got), "a <b> & c") {
		t.Fatalf("%v\n%s", err, got)
	}
}

func TestSameBytesWhateverTheFileOrder(t *testing.T) {
	names := []string{"projects/example-runner.yaml", "skills/example-reports.yaml"}
	build := func(order []string) (string, string) {
		root := t.TempDir()
		for _, n := range order {
			b, err := os.ReadFile("../../testdata/example/entries/" + n)
			if err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(root, "entries", n)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		e, pr := entry.Load(os.DirFS(root))
		if len(pr) != 0 {
			t.Fatal(pr)
		}
		j, err := render.JSON(e)
		if err != nil {
			t.Fatal(err)
		}
		return string(j), string(render.Readme(e))
	}
	j1, r1 := build(names)
	j2, r2 := build([]string{names[1], names[0]})
	j3, r3 := build(names)
	if j1 != j2 || j1 != j3 || r1 != r2 || r1 != r3 {
		t.Fatal("output differs between runs")
	}
}

func TestReadme(t *testing.T) {
	e := exampleEntries(t)
	e[0].Affiliated = true
	e[0].Name = "a_b *c* [d](e) <img> `f` #g |h| ~i~ &amp; j\\"
	e[1].Status, e[1].Verdict = "using", "**bold**"
	closed := e[0]
	closed.Slug, closed.Name, closed.License, closed.Repo = "shut", "Shut", "", ""
	custom := e[0]
	custom.Slug, custom.Name, custom.License, custom.LicenseNote = "own", "Own", "custom", "Own [terms]"
	got := string(render.Readme([]entry.Entry{e[0], closed, custom, e[1]}))
	for _, want := range []string{
		"generated, do not edit", "## Status", "## Contents", "## Licenses", "## Projects", "## Skills",
		"### Inference, serving and local AI", "(#inference-serving-and-local-ai)", "### Documents and office work",
		`a\_b \*c\* \[d\](e) \<img\> \` + "`f\\`" + ` \#g \|h\| \~i\~ \&amp; j\\`,
		`\*\*bold\*\*`, `Own \[terms\]`, "(<https://runner.example.com>)", "Made by Arthur", "Closed source",
		"Custom license", "License unclear", "Apache-2.0", "Free", "Claude Code, Codex", "Developers, Researchers",
		"| License | Projects | Skills |", "| Apache-2.0 | 1 | 0 |", "| Closed source | 1 | 0 |", "| License unclear | 0 | 1 |",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "### Models") {
		t.Error("an empty category has no section")
	}
}
