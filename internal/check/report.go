package check

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/arxdsilva/awesome-ai/internal/entry"
)

const (
	inactiveAfter = 365 * 24 * time.Hour
	reviewDays    = 90
	// maxReport keeps the report under GitHub's 65536 characters per issue.
	maxReport = 60000
	moreRoom  = 40 // for the "and <n> more" line
)

type section int

// The sections, in report order.
const (
	dead section = iota
	unresolved
	archived
	relicensed
	renamed
	inactive
	notReviewed
	notOnGitHub
	couldNot
	sectionCount
)

var titles = [sectionCount]string{
	"Dead", "Domain did not resolve", "Archived", "License changed", "Renamed", "Inactive",
	"Not reviewed", "Not on GitHub", "Could not check",
}

// Report is what a check found.
type Report struct{ lines [sectionCount][]string }

// file is the path of an entry. Reports name entries by it, so nothing in a
// report can mention a GitHub user.
func file(e entry.Entry) string { return "entries/" + e.Type + "s/" + e.Slug + ".yaml" }

func (r *Report) add(s section, e entry.Entry, detail string) {
	r.lines[s] = append(r.lines[s], "- `"+file(e)+"` "+detail+"\n")
}

func (r *Report) failure(e entry.Entry, url string, res result) {
	if res.failed() {
		r.add(res.section, e, "<"+url+">: "+res.problem)
	}
}

// repository compares what GitHub says with the entry.
func (r *Report) repository(e entry.Entry, repo string, info repoInfo, now time.Time) {
	link := "<" + e.Repo + ">"
	switch {
	case info.archived:
		r.add(archived, e, link)
	case !info.pushed.IsZero() && now.Sub(info.pushed) > inactiveAfter:
		r.add(inactive, e, link+": last push "+info.pushed.UTC().Format(time.DateOnly))
	}
	if info.fullName != "" && !strings.EqualFold(info.fullName, repo) {
		r.add(renamed, e, link+": now `"+info.fullName+"`")
	}
	if licenseChanged(e, info.license) {
		was := e.License
		if was == "" {
			was = "no license"
		}
		r.add(relicensed, e, link+": GitHub says `"+info.license+"`, the entry says `"+was+"`")
	}
}

// licenseChanged reports whether the API's license is none of the entry's. It
// cannot tell for custom or unclear terms, or a license of the skill's own.
func licenseChanged(e entry.Entry, api string) bool {
	if api == "" || e.License == entry.LicenseCustom || e.License == entry.LicenseUnclear || e.LicenseFile != "" {
		return false
	}
	base := func(id string) string {
		return strings.TrimSuffix(strings.TrimSuffix(id, "-only"), "-or-later")
	}
	return !slices.ContainsFunc(entry.LicenseIDs(e.License), func(id string) bool { return base(id) == base(api) })
}

// review flags closed products nobody has looked at for a while.
func (r *Report) review(e entry.Entry, now time.Time) {
	if e.Type != entry.Project || e.License != "" {
		return
	}
	reviewed, err := time.Parse(time.DateOnly, e.ReviewedAt)
	if err != nil {
		return // entry.Load refuses such a date
	}
	y, m, d := now.UTC().Date()
	days := int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Sub(reviewed).Hours() / 24)
	if days < 0 || days > reviewDays {
		r.add(notReviewed, e, "<"+e.URL+">: reviewed_at "+e.ReviewedAt)
	}
}

// Findings counts what needs a second look. "Could not check" and "Not on
// GitHub" are not findings.
func (r Report) Findings() int {
	n := 0
	for s := dead; s < notOnGitHub; s++ {
		n += len(r.lines[s])
	}
	return n
}

// Markdown is the report as an issue body.
func (r Report) Markdown() string {
	var b strings.Builder
	b.WriteString("Weekly check of the entries. Nothing was changed.\n")
	// An unchecked entry is not a clean one, so say how many there are.
	switch unchecked := strconv.Itoa(len(r.lines[couldNot])) + " could not be checked.\n"; {
	case r.Findings() == 0 && len(r.lines[couldNot]) == 0:
		b.WriteString("\nNo findings.\n")
	case r.Findings() == 0:
		b.WriteString("\nNo findings so far: " + unchecked)
	case len(r.lines[couldNot]) > 0:
		b.WriteString("\n" + unchecked)
	}
	omitted := 0
	for s, lines := range r.lines {
		head := "\n## " + titles[s] + "\n\n"
		if section(s) == notOnGitHub {
			head += "These repos are not on GitHub: archive, license and activity not checked.\n\n"
		}
		for _, l := range lines {
			if omitted > 0 || b.Len()+len(head)+len(l) > maxReport-moreRoom {
				omitted++
				continue
			}
			b.WriteString(head + l)
			head = ""
		}
	}
	if omitted > 0 {
		b.WriteString("\nand " + strconv.Itoa(omitted) + " more\n")
	}
	return b.String()
}
