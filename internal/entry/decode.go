package entry

import (
	"slices"

	"gopkg.in/yaml.v3"
)

// Who may have a field. A field with no rule here is for both types.
var fieldTypes = map[string]string{
	"path": Skill, "license_file": Skill, "agents": Skill, "install": Skill, "runs_scripts": Skill,
	"open_source": Project, "pricing": Project,
}

var fieldNames = []string{
	"name", "category", "url", "repo", "path", "summary", "audience", "license", "license_note",
	"license_file", "open_source", "pricing", "status", "verdict", "reviewed_at", "last_commit",
	"reviewed_commit", "agents", "install", "runs_scripts", "affiliated",
}

// decoder reads the fields of one file and reports what is wrong with them.
type decoder struct {
	file   string
	l      *loader
	values map[string]*yaml.Node
}

func (d *decoder) add(field, msg string) { d.l.add(d.file, field, msg) }

func (d *decoder) has(field string) bool { return d.values[field] != nil }

// collect keeps the known fields of the type and reports the others.
func (d *decoder) collect(doc *yaml.Node, typ string) {
	seen := map[string]bool{}
	for i := 0; i+1 < len(doc.Content); i += 2 {
		key := doc.Content[i].Value
		switch {
		case seen[key]:
			d.add(key, "is repeated")
		case !slices.Contains(fieldNames, key):
			d.add(key, "unknown field")
		case fieldTypes[key] != "" && fieldTypes[key] != typ:
			d.add(key, "not allowed for a "+typ)
		default:
			d.values[key] = doc.Content[i+1]
		}
		seen[key] = true
	}
}

// text reads a string field and checks it. A missing field is a problem only
// when required.
func (d *decoder) text(field string, required bool, check func(string) string) string {
	n := d.values[field]
	if n == nil {
		if required {
			d.add(field, "is required")
		}
		return ""
	}
	s, ok := text(n)
	if !ok {
		d.add(field, "must be a text value")
		return ""
	}
	if msg := check(s); msg != "" {
		d.add(field, msg)
	}
	return s
}

func (d *decoder) line(field string, required bool, max int) string {
	return d.text(field, required, func(s string) string { return oneLine(s, max) })
}

func (d *decoder) oneOf(field string, allowed ...string) string {
	return d.text(field, true, func(s string) string {
		if !slices.Contains(allowed, s) {
			msg := "must be one of"
			for _, a := range allowed {
				msg += " " + a
			}
			return msg
		}
		return ""
	})
}

func (d *decoder) boolean(field string, required bool) *bool {
	n := d.values[field]
	if n == nil {
		if required {
			d.add(field, "is required")
		}
		return nil
	}
	var b bool
	if n.Kind != yaml.ScalarNode || n.Tag != "!!bool" || n.Decode(&b) != nil {
		d.add(field, "must be true or false")
		return nil
	}
	return &b
}

// list reads a required list of one or more different values.
func (d *decoder) list(field string, check func(string) string) []string {
	n := d.values[field]
	if n == nil {
		d.add(field, "is required")
		return nil
	}
	if n.Kind != yaml.SequenceNode || len(n.Content) == 0 {
		d.add(field, "must be a list with at least one value")
		return nil
	}
	out := make([]string, 0, len(n.Content))
	for _, item := range n.Content {
		s, ok := text(item)
		switch {
		case !ok:
			d.add(field, "must hold text values")
		case slices.Contains(out, s):
			d.add(field, "has a repeated value")
		default:
			if msg := check(s); msg != "" {
				d.add(field, msg)
			}
			out = append(out, s)
		}
	}
	return out
}

func (d *decoder) entry(doc *yaml.Node, typ string) Entry {
	d.collect(doc, typ)
	skill := typ == Skill
	e := Entry{
		Name: d.line("name", true, 60),
		Category: d.text("category", true, func(s string) string {
			if !slices.ContainsFunc(categories, func(c Category) bool { return c.Type == typ && c.Slug == s }) {
				return "is not a " + typ + " category"
			}
			return ""
		}),
		URL:        d.text("url", true, webURL),
		Repo:       d.text("repo", skill, repoURL),
		Path:       d.text("path", false, relPath),
		Summary:    d.line("summary", true, 160),
		Status:     d.oneOf("status", StatusUsing, StatusTested, StatusListed),
		Verdict:    d.line("verdict", false, 200),
		ReviewedAt: d.text("reviewed_at", true, date),
	}
	d.audience(&e)
	d.licence(&e, typ)
	d.history(&e, skill)
	if skill {
		e.Agents = d.list("agents", func(s string) string { return oneLine(s, 40) })
		e.Install = d.line("install", true, 300)
		e.RunsScripts = d.boolean("runs_scripts", true)
	} else {
		e.Pricing = d.oneOf("pricing", "free", "freemium", "paid", "usage")
	}
	if a := d.boolean("affiliated", false); a != nil {
		e.Affiliated = *a
	}
	if d.has("verdict") && e.Status == StatusListed {
		d.add("verdict", "is only for using or tested")
	}
	return e
}

func (d *decoder) audience(e *Entry) {
	e.Audience = d.list("audience", func(s string) string {
		if !slices.ContainsFunc(audiences, func(a Audience) bool { return a.Slug == s }) {
			return "unknown audience " + s
		}
		return ""
	})
	if len(e.Audience) > 1 && slices.Contains(e.Audience, Everyone) {
		d.add("audience", "everyone stands alone")
	}
}

func (d *decoder) licence(e *Entry, typ string) {
	e.License = d.text("license", typ == Skill, func(s string) string {
		if s != LicenseCustom && s != LicenseUnclear && !isSPDX(s) {
			return "must be an SPDX id, A OR B, A AND B, custom or unclear"
		}
		return ""
	})
	noTerms := e.License == LicenseCustom || e.License == LicenseUnclear
	e.LicenseNote = d.line("license_note", noTerms, 120)
	if typ == Skill {
		e.LicenseFile = d.text("license_file", false, relPath)
		return
	}
	e.OpenSource = d.boolean("open_source", true)
	if e.OpenSource != nil && *e.OpenSource && (!d.has("license") || noTerms) {
		d.add("open_source", "true needs an SPDX license")
	}
}

// history reads the commit fields, which describe repo.
func (d *decoder) history(e *Entry, skill bool) {
	repo := d.has("repo")
	e.LastCommit = d.text("last_commit", skill || repo, date)
	e.ReviewedCommit = d.text("reviewed_commit", skill, func(s string) string {
		if !commitRe.MatchString(s) {
			return "must be 12 lowercase hex characters"
		}
		return ""
	})
	for _, f := range []string{"last_commit", "reviewed_commit"} {
		if !skill && !repo && d.has(f) {
			d.add(f, "needs repo")
		}
	}
}
