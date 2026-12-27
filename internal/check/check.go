// Package check looks at the live links and repositories of the entries and
// reports what needs a second look. It never changes an entry.
package check

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/arxdsilva/awesome-ai/internal/entry"
)

// Limits used when Options leaves them at zero.
const (
	DefaultWorkers = 8
	DefaultTimeout = 10 * time.Minute
)

// Options are the inputs of a check. Token is sent to APIBase only.
type Options struct {
	Client  *http.Client
	APIBase string
	Token   string
	Now     time.Time
	Workers int
	Timeout time.Duration // the whole check
}

// target is one thing to fetch: a page, or a GitHub repository when repo is
// "owner/name".
type target struct{ url, repo string }

// key is the same for two targets that need one request.
func (t target) key() string {
	if t.repo != "" {
		return "repo " + strings.ToLower(t.repo)
	}
	return "url " + t.url
}

// githubRepo returns "owner/name" for https://github.com/<owner>/<name>.
func githubRepo(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	owner, name, ok := strings.Cut(strings.Trim(u.Path, "/"), "/")
	name = strings.TrimSuffix(name, ".git")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return "", false
	}
	return owner + "/" + name, true
}

// targets lists each distinct page and repository once, in entry order.
func targets(entries []entry.Entry) []target {
	var out []target
	seen := map[string]bool{}
	add := func(t target) {
		if !seen[t.key()] {
			seen[t.key()] = true
			out = append(out, t)
		}
	}
	for _, e := range entries {
		if repo, ok := githubRepo(e.Repo); ok {
			add(target{url: e.Repo, repo: repo})
		}
	}
	for _, e := range entries {
		if repo, ok := githubRepo(e.URL); !ok || !seen[target{repo: repo}.key()] {
			add(target{url: e.URL})
		}
		if _, ok := githubRepo(e.Repo); !ok && e.Repo != "" {
			add(target{url: e.Repo})
		}
	}
	return out
}

// Run checks the entries. It fetches with at most Workers requests at once and
// gives up after Timeout; what it did not reach is under "Could not check".
func Run(ctx context.Context, entries []entry.Entry, o Options) Report {
	if o.Client == nil {
		o.Client = NewClient()
	}
	if o.Workers <= 0 {
		o.Workers = DefaultWorkers
	}
	if o.Timeout <= 0 {
		o.Timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()

	list := targets(entries)
	results := make([]result, len(list))
	f := newFetcher(o)
	next := make(chan int)
	var wg sync.WaitGroup
	for range o.Workers {
		wg.Go(func() {
			for i := range next {
				results[i] = f.fetch(ctx, list[i])
			}
		})
	}
	for i := range list {
		next <- i // a fetch after the deadline fails at once, so this never stalls
	}
	close(next)
	wg.Wait()

	found := map[string]result{}
	for i, t := range list {
		found[t.key()] = results[i]
	}
	return build(entries, found, o.Now)
}

// build turns the results into report lines, per entry.
func build(entries []entry.Entry, found map[string]result, now time.Time) Report {
	var r Report
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b entry.Entry) int { return cmp.Compare(file(a), file(b)) })
	for _, e := range sorted {
		repo, onGitHub := githubRepo(e.Repo)
		if onGitHub {
			res := found[target{repo: repo}.key()]
			if res.failed() {
				r.failure(e, e.Repo, res)
			} else {
				r.repository(e, repo, res.repo, now)
			}
		} else if e.Repo != "" {
			r.add(notOnGitHub, e, "<"+e.Repo+">")
			if e.Repo != e.URL {
				r.failure(e, e.Repo, found[target{url: e.Repo}.key()])
			}
		}
		urlRepo, isRepo := githubRepo(e.URL)
		if !onGitHub || !isRepo || !strings.EqualFold(urlRepo, repo) {
			res, ok := found[target{url: e.URL}.key()]
			if !ok { // url is another entry's repository
				res = found[target{repo: urlRepo}.key()]
			}
			r.failure(e, e.URL, res)
		}
		r.review(e, now)
	}
	return r
}
