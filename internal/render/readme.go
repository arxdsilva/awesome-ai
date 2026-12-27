package render

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/arxdsilva/awesome-ai/internal/entry"
)

const intro = `<!-- generated, do not edit: change entries/ and run "go run ./cmd/awesome generate" -->
# Awesome AI

A curated list of AI projects and AI skills. It feeds https://arxdsilva.com/ai.
To add or fix an entry, read [CONTRIBUTING.md](CONTRIBUTING.md). The code is MIT
licensed ([LICENSE](LICENSE)); the entries and generated files are CC0-1.0
([LICENSE-DATA](LICENSE-DATA)).

## Status

- using: Arthur uses it.
- tested: Arthur tried it.
- listed: it meets the criteria. Arthur has not tested it.

`

var (
	sections = []struct{ typ, title string }{{entry.Project, "Projects"}, {entry.Skill, "Skills"}}
	pricing  = map[string]string{"free": "Free", "freemium": "Free and paid plans", "paid": "Paid", "usage": "Pay per use"}
	escaper  = strings.NewReplacer(`\`, `\\`, "`", "\\`", `*`, `\*`, `_`, `\_`, `[`, `\[`, `]`, `\]`,
		`<`, `\<`, `>`, `\>`, `#`, `\#`, `|`, `\|`, `~`, `\~`, `!`, `\!`, `&`, `\&`)
)

// Readme is README.md.
func Readme(entries []entry.Entry) []byte {
	var b bytes.Buffer
	b.WriteString(intro)
	contents(&b, entries)
	licenses(&b, entries)
	for _, s := range sections {
		fmt.Fprintf(&b, "## %s\n\n", s.title)
		for _, c := range entry.Categories() {
			group := in(entries, c)
			if c.Type != s.typ || len(group) == 0 {
				continue
			}
			fmt.Fprintf(&b, "### %s\n\n", c.Name)
			for _, e := range group {
				item(&b, e)
			}
			b.WriteString("\n")
		}
	}
	return append(bytes.TrimRight(b.Bytes(), "\n"), '\n')
}

func in(entries []entry.Entry, c entry.Category) []entry.Entry {
	var out []entry.Entry
	for _, e := range entries {
		if e.Type == c.Type && e.Category == c.Slug {
			out = append(out, e)
		}
	}
	return out
}

func contents(b *bytes.Buffer, entries []entry.Entry) {
	b.WriteString("## Contents\n\n")
	for _, s := range sections {
		fmt.Fprintf(b, "- [%s](#%s)\n", s.title, anchor(s.title))
		for _, c := range entry.Categories() {
			if n := len(in(entries, c)); c.Type == s.typ && n > 0 {
				fmt.Fprintf(b, "  - [%s](#%s) (%d)\n", c.Name, anchor(c.Name), n)
			}
		}
	}
	b.WriteString("\n")
}

// anchor is the id GitHub gives a heading.
func anchor(heading string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r):
			return unicode.ToLower(r)
		}
		return -1
	}, heading)
}

// licenseLabel is the license as a reader sees it.
func licenseLabel(e entry.Entry) string {
	switch e.License {
	case "":
		return "Closed source"
	case entry.LicenseCustom:
		return "Custom license"
	case entry.LicenseUnclear:
		return "License unclear"
	}
	return e.License
}

// licenses is the license split, most used first.
func licenses(b *bytes.Buffer, entries []entry.Entry) {
	count := map[string]map[string]int{}
	total := map[string]int{}
	for _, e := range entries {
		label := licenseLabel(e)
		if count[label] == nil {
			count[label] = map[string]int{}
		}
		count[label][e.Type]++
		total[label]++
	}
	labels := slices.SortedFunc(maps.Keys(total), func(x, y string) int {
		return cmp.Or(cmp.Compare(total[y], total[x]), cmp.Compare(x, y))
	})
	b.WriteString("## Licenses\n\n| License | Projects | Skills |\n| --- | --- | --- |\n")
	for _, l := range labels {
		fmt.Fprintf(b, "| %s | %d | %d |\n", l, count[l][entry.Project], count[l][entry.Skill])
	}
	b.WriteString("\n")
}

func item(b *bytes.Buffer, e entry.Entry) {
	// The URL has no spaces, <, > or backtick, so <...> holds it as it is.
	fmt.Fprintf(b, "- [%s](<%s>): %s\n", escaper.Replace(e.Name), e.URL, escaper.Replace(e.Summary))
	meta := []string{"Status: " + e.Status, "License: " + licenseLabel(e)}
	if e.LicenseNote != "" {
		meta[1] += " (" + escaper.Replace(e.LicenseNote) + ")"
	}
	if e.Type == entry.Project {
		meta = append(meta, "Pricing: "+pricing[e.Pricing])
	} else {
		agents := make([]string, len(e.Agents))
		for i, a := range e.Agents {
			agents[i] = escaper.Replace(a)
		}
		meta = append(meta, "Agents: "+strings.Join(agents, ", "))
	}
	var names []string
	for _, a := range entry.Audiences() {
		if slices.Contains(e.Audience, a.Slug) {
			names = append(names, a.Name)
		}
	}
	meta = append(meta, "For: "+strings.Join(names, ", "))
	if e.Affiliated {
		meta = append(meta, "Made by Arthur")
	}
	fmt.Fprintf(b, "  <br>%s\n", strings.Join(meta, " · "))
	if e.Verdict != "" {
		fmt.Fprintf(b, "  <br>Arthur: %s\n", escaper.Replace(e.Verdict))
	}
}
