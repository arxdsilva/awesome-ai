package entry

import (
	_ "embed" // the SPDX id list
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Licence values that are not SPDX ids.
const (
	LicenseCustom  = "custom"
	LicenseUnclear = "unclear"
)

// spdxList holds the ids from packaging.licenses._spdx (Python "packaging").
//
//go:embed spdx.txt
var spdxList string

var (
	spdx      = idSet(spdxList)
	commitRe  = regexp.MustCompile(`^[0-9a-f]{12}$`)
	licenseOp = regexp.MustCompile(` (?:OR|AND) `)
)

// LicenseIDs splits "A OR B" and "A AND B" into ids.
func LicenseIDs(license string) []string { return licenseOp.Split(license, -1) }

func idSet(list string) map[string]bool {
	m := map[string]bool{}
	for _, id := range strings.Fields(list) {
		m[id] = true
	}
	return m
}

// isSPDX reports whether s is one id, or two joined by OR or AND.
func isSPDX(s string) bool {
	ids := LicenseIDs(s)
	return len(ids) <= 2 && !slices.ContainsFunc(ids, func(id string) bool { return !spdx[id] })
}

// oneLine returns what is wrong with a one-line text of at most max characters.
func oneLine(s string, max int) string {
	switch {
	case strings.TrimSpace(s) == "":
		return "must not be empty"
	case strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }):
		return "must be one line with no control characters"
	case strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Bidi_Control, r) }):
		return "must have no bidirectional control characters"
	case utf8.RuneCountInString(s) > max:
		return "must be at most " + strconv.Itoa(max) + " characters"
	}
	return ""
}

func webURL(s string) string {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil ||
		strings.ContainsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune("<>`", r) }) {
		return "must be an http or https URL with a host, no user info, spaces, <, > or backtick"
	}
	return ""
}

// repoURL is webURL, and for GitHub the address of the repository root.
func repoURL(s string) string {
	if msg := webURL(s); msg != "" {
		return msg
	}
	u, _ := url.Parse(s) // webURL parsed it
	// u.Path is decoded, so %2e is caught too. The check puts it in an API path.
	if slices.ContainsFunc(strings.Split(u.Path, "/"), func(p string) bool { return p == "." || p == ".." }) {
		return "must have no . or .. path segments"
	}
	if strings.EqualFold(u.Hostname(), "github.com") {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) != 2 || u.RawQuery != "" || u.Fragment != "" {
			return "must be the repository root, https://github.com/<owner>/<repo>"
		}
	}
	return ""
}

func relPath(s string) string {
	if oneLine(s, 300) != "" || path.IsAbs(s) || path.Clean(s) != s || s == "." || s == ".." ||
		strings.HasPrefix(s, "../") || strings.Contains(s, `\`) {
		return "must be a clean relative path inside the repo, with no .."
	}
	return ""
}

func date(s string) string {
	if _, err := time.Parse(time.DateOnly, s); err != nil {
		return "must be a real date as YYYY-MM-DD"
	}
	return ""
}

// text reads a scalar as it was written, so digits-only commits and unquoted
// dates stay the same.
func text(n *yaml.Node) (string, bool) {
	if n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return "", false
	}
	return n.Value, true
}
