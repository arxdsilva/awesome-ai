// Package entry reads the YAML files under entries/ and checks each one
// against the schema.
package entry

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Entry types. The type of an entry comes from its folder.
const (
	Project = "project"
	Skill   = "skill"
)

// Entry is one project or skill, in the key order of directory.json. Slug and
// Type come from the file's path. OpenSource and RunsScripts are pointers so a
// type that does not have the field leaves it out of the JSON.
type Entry struct {
	Slug           string   `json:"slug"`
	Type           string   `json:"type"`
	Name           string   `json:"name"`
	Category       string   `json:"category"`
	URL            string   `json:"url"`
	Repo           string   `json:"repo,omitempty"`
	Path           string   `json:"path,omitempty"`
	Summary        string   `json:"summary"`
	Audience       []string `json:"audience"`
	License        string   `json:"license,omitempty"`
	LicenseNote    string   `json:"license_note,omitempty"`
	LicenseFile    string   `json:"license_file,omitempty"`
	OpenSource     *bool    `json:"open_source,omitempty"`
	Pricing        string   `json:"pricing,omitempty"`
	Status         string   `json:"status"`
	Verdict        string   `json:"verdict,omitempty"`
	ReviewedAt     string   `json:"reviewed_at"`
	LastCommit     string   `json:"last_commit,omitempty"`
	ReviewedCommit string   `json:"reviewed_commit,omitempty"`
	Agents         []string `json:"agents,omitempty"`
	Install        string   `json:"install,omitempty"`
	RunsScripts    *bool    `json:"runs_scripts,omitempty"`
	Affiliated     bool     `json:"affiliated"`
}

// Problem is one thing wrong with one entry file.
type Problem struct{ File, Field, Msg string }

// String is "entries/projects/x.yaml: pricing: must be ...".
func (p Problem) String() string { return p.File + ": " + p.Field + ": " + p.Msg }

// Statuses an entry can have.
const (
	StatusUsing  = "using"
	StatusTested = "tested"
	StatusListed = "listed"
)

const (
	root    = "entries"
	maxSlug = 60
)

var (
	slugRe  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	folders = map[string]string{"projects": Project, "skills": Skill}
)

// Load reads every entry in fsys, the repository root. It returns the entries
// that have no problem, in directory order, and every problem, sorted by file
// then field.
func Load(fsys fs.FS) ([]Entry, []Problem) {
	l := loader{fsys: fsys, urls: map[string]string{}}
	if info, err := fs.Stat(fsys, root); err != nil || !info.IsDir() {
		return nil, []Problem{{File: root, Field: "folder", Msg: "no entries folder here"}}
	}
	// The walk function returns no error, so WalkDir has none to report.
	_ = fs.WalkDir(fsys, root, l.visit)
	slices.SortStableFunc(l.problems, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Field, b.Field))
	})
	slices.SortFunc(l.entries, compare)
	return l.entries, l.problems
}

// compare is the order of directory.json: type, category, name, slug.
func compare(a, b Entry) int {
	rank := func(e Entry) int {
		return slices.IndexFunc(categories, func(c Category) bool { return c.Type == e.Type && c.Slug == e.Category })
	}
	// Project categories come first, so the rank orders the types too.
	return cmp.Or(cmp.Compare(rank(a), rank(b)),
		cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Slug, b.Slug))
}

type loader struct {
	fsys     fs.FS
	urls     map[string]string // type and url to the first file that has it
	entries  []Entry
	problems []Problem
}

func (l *loader) add(file, field, msg string) {
	l.problems = append(l.problems, Problem{File: file, Field: field, Msg: msg})
}

// visit is the fs.WalkDir function. It visits files in lexical order.
func (l *loader) visit(file string, d fs.DirEntry, err error) error {
	switch dir, name := path.Split(file); {
	case err != nil:
		l.add(file, "file", "cannot be read")
	case file == root:
	case d.IsDir():
		if dir != root+"/" || folders[name] == "" {
			l.add(file, "folder", "only entries/projects and entries/skills are allowed")
			return fs.SkipDir
		}
	default:
		typ := folders[path.Base(dir)]
		slug, isYAML := strings.CutSuffix(name, ".yaml")
		if typ == "" || path.Dir(path.Clean(dir)) != root || !isYAML || !d.Type().IsRegular() {
			l.add(file, "file", "only <slug>.yaml files in entries/projects and entries/skills are allowed")
			return nil
		}
		l.read(file, typ, slug)
	}
	return nil
}

func (l *loader) read(file, typ, slug string) {
	before := len(l.problems)
	if !slugRe.MatchString(slug) || len(slug) > maxSlug {
		l.add(file, "slug", "the file name must be lowercase words joined by -, at most 60 characters")
	}
	data, err := fs.ReadFile(l.fsys, file)
	if err != nil {
		l.add(file, "file", "cannot be read")
		return
	}
	doc, err := document(data)
	if err != nil {
		l.add(file, "yaml", err.Error())
		return
	}
	d := decoder{file: file, l: l, values: map[string]*yaml.Node{}}
	e := d.entry(doc, typ)
	e.Slug, e.Type = slug, typ
	if e.URL != "" {
		key := typ + " " + e.URL
		if first, ok := l.urls[key]; ok {
			l.add(file, "url", "is also the url of "+first)
		} else {
			l.urls[key] = file
		}
	}
	if len(l.problems) == before {
		l.entries = append(l.entries, e)
	}
}

// document returns the one mapping a file must hold.
func document(data []byte) (*yaml.Node, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc, extra yaml.Node
	if err := dec.Decode(&doc); errors.Is(err, io.EOF) {
		return nil, errors.New("the file is empty")
	} else if err != nil {
		return nil, fmt.Errorf("%s", strings.TrimPrefix(err.Error(), "yaml: "))
	}
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("must hold one document")
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("must be a list of field: value lines")
	}
	return doc.Content[0], nil
}
