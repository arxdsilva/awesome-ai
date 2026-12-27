package cli

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arxdsilva/awesome-ai/internal/check"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "entries"), os.DirFS("../../testdata/example/entries")); err != nil {
		t.Fatal(err)
	}
	return root
}

func run(args ...string) (int, string, string) {
	var out, errs bytes.Buffer
	code := Run(context.Background(), args, func(string) string { return "" }, &out, &errs)
	return code, out.String(), errs.String()
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	m := map[string]string{}
	err := fs.WalkDir(os.DirFS(root), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(filepath.Join(root, p))
		i, _ := d.Info()
		m[p] = string(b) + i.ModTime().String()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestValidate(t *testing.T) {
	root := repoRoot(t)
	code, out, errs := run("validate", "-root", root)
	if code != 0 || errs != "" || !strings.HasPrefix(out, "1 projects, 1 skills: 2 listed, 0 tested, 0 using, 0 verdicts\n") {
		t.Fatal(code, out, errs)
	}
	if !strings.Contains(out, "project category inference has 1 ") || !strings.Contains(out, "skill category engineering has 0 ") {
		t.Error(out)
	}
	write(t, filepath.Join(root, "entries/projects/bad.yaml"), "name: x\n")
	code, out, errs = run("validate", "-root", root)
	if code != 1 || out != "" || !strings.Contains(errs, "entries/projects/bad.yaml: pricing: ") {
		t.Fatal(code, out, errs)
	}
	if code, _, errs = run("validate", "-root", t.TempDir()); code != 1 || !strings.Contains(errs, "entries") {
		t.Fatal(code, errs)
	}
}

func TestGenerate(t *testing.T) {
	root := repoRoot(t)
	if code, _, errs := run("generate", "-check", "-root", root); code != 1 || !strings.Contains(errs, "directory.json") || !strings.Contains(errs, "README.md") {
		t.Fatal(code, errs)
	}
	if len(snapshot(t, root)) != 2 {
		t.Fatal("-check wrote a file")
	}
	if code, _, errs := run("generate", "-root", root); code != 0 {
		t.Fatal(errs)
	}
	got, _ := os.ReadFile(filepath.Join(root, "directory.json"))
	want, _ := os.ReadFile("../../testdata/example/directory.json")
	if !bytes.Equal(got, want) {
		t.Fatal("directory.json differs from the golden file")
	}
	before := snapshot(t, root)
	if code, _, errs := run("generate", "-check", "-root", root); code != 0 {
		t.Fatal(errs)
	}
	write(t, filepath.Join(root, "README.md"), "old")
	before = snapshot(t, root)
	if code, _, errs := run("generate", "-check", "-root", root); code != 1 || !strings.Contains(errs, "README.md") || strings.Contains(errs, "directory.json") {
		t.Fatal(code, errs)
	}
	after := snapshot(t, root)
	for k, v := range before {
		if after[k] != v {
			t.Error("-check changed", k)
		}
	}
	write(t, filepath.Join(root, "entries/projects/bad.yaml"), "name: x\n")
	if code, _, _ := run("generate", "-root", root); code != 1 {
		t.Fatal("generated from bad entries")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "README.md")); string(b) != "old" {
		t.Fatal("wrote despite problems")
	}
}

func TestGenerateWriteError(t *testing.T) {
	root := repoRoot(t)
	if err := os.Mkdir(filepath.Join(root, "directory.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"generate", "-root", root}, {"generate", "-check", "-root", root}} {
		if code, _, errs := run(args...); code != 1 || errs == "" {
			t.Fatal(args, code, errs)
		}
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}, {"validate", "-bad"}, {"validate", "extra"}, {"validate", "-check"}} {
		if code, _, errs := run(args...); code != 2 || errs == "" {
			t.Error(args, code, errs)
		}
	}
}

type rt func(*http.Request) (*http.Response, error)

func (f rt) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// fake points check at srv: every host is served by it, so no DNS is used.
func fake(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	old := checkOptions
	t.Cleanup(func() { checkOptions = old })
	checkOptions = func() check.Options {
		return check.Options{
			Client: &http.Client{Transport: rt(func(r *http.Request) (*http.Response, error) {
				r = r.Clone(r.Context())
				r.URL.Scheme, r.URL.Host = "http", strings.TrimPrefix(srv.URL, "http://")
				return http.DefaultTransport.RoundTrip(r)
			})},
			APIBase: srv.URL,
			Now:     time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
		}
	}
}

func TestCheck(t *testing.T) {
	root := repoRoot(t)
	fake(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	before := snapshot(t, root)
	report := filepath.Join(t.TempDir(), "report.md")
	code, out, errs := run("check", "-root", root, "-out", report)
	if code != 0 || out != "findings=4\n" || errs != "" {
		t.Fatal(code, out, errs)
	}
	after := snapshot(t, root)
	if len(after) != len(before) {
		t.Fatal("check added a file under the root")
	}
	for k, v := range before {
		if after[k] != v {
			t.Error("check changed", k)
		}
	}
	md, err := os.ReadFile(report)
	if err != nil || !strings.Contains(string(md), "## Dead") {
		t.Fatal(err, string(md))
	}
	if code, out, _ = run("check", "-root", root); code != 0 || out != string(md) {
		t.Fatal(code, out)
	}
	if code, _, _ = run("check", "-root", root, "-out", filepath.Join(root, "no", "dir.md")); code != 1 {
		t.Fatal("write error:", code)
	}
	write(t, filepath.Join(root, "entries/projects/bad.yaml"), "name: x\n")
	if code, _, _ = run("check", "-root", root); code != 1 {
		t.Fatal("checked bad entries")
	}
}

func TestCheckToken(t *testing.T) {
	var mu sync.Mutex // the handlers run concurrently
	var auth []string
	fake(t, func(w http.ResponseWriter, r *http.Request) {
		if a := r.Header.Get("Authorization"); a != "" {
			mu.Lock()
			auth = append(auth, r.URL.Path+" "+a)
			mu.Unlock()
		}
		_, _ = io.WriteString(w, "{}")
	})
	root := repoRoot(t)
	env := func(k string) string { return map[string]string{"GITHUB_TOKEN": "tok"}[k] }
	if code := Run(context.Background(), []string{"check", "-root", root}, env, io.Discard, io.Discard); code != 0 {
		t.Fatal(code)
	}
	for _, a := range auth {
		if !strings.HasPrefix(a, "/repos/") {
			t.Error("token sent to", a)
		}
	}
	if len(auth) != 2 {
		t.Error(auth)
	}
}

func TestCheckStopped(t *testing.T) {
	fake(t, func(http.ResponseWriter, *http.Request) {})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	report := filepath.Join(t.TempDir(), "report.md")
	code := Run(ctx, []string{"check", "-root", repoRoot(t), "-out", report}, func(string) string { return "" }, io.Discard, io.Discard)
	if _, err := os.Stat(report); code != 1 || err == nil {
		t.Fatal("a stopped check wrote a report", code)
	}
}

func TestRealOptions(t *testing.T) {
	o := checkOptions()
	if o.APIBase != "https://api.github.com" || o.Workers != 8 || o.Timeout != 10*time.Minute || o.Client == nil || time.Since(o.Now) > time.Minute {
		t.Fatalf("%+v", o)
	}
}
