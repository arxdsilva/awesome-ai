package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/arxdsilva/awesome-ai/internal/entry"
)

var now = time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC)

type rt func(*http.Request) (*http.Response, error)

func (f rt) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func resp(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

func project(slug, url string) entry.Entry {
	return entry.Entry{Slug: slug, Type: entry.Project, URL: url, License: "MIT", ReviewedAt: "2026-12-25"}
}

func repoEntry(slug, repo, license string) entry.Entry {
	e := project(slug, "https://github.com/"+repo)
	e.Repo, e.License = e.URL, license
	return e
}

func run(t *testing.T, client *http.Client, api string, entries ...entry.Entry) Report {
	t.Helper()
	return Run(context.Background(), entries, Options{
		Client: client, APIBase: api, Now: now, Workers: 4, Timeout: time.Minute,
	})
}

// block is the text of one "## <title>" block.
func block(md, title string) string {
	_, after, ok := strings.Cut(md, "## "+title+"\n")
	if !ok {
		return ""
	}
	body, _, _ := strings.Cut(after, "\n## ")
	return body
}

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout @someone" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

func TestSections(t *testing.T) {
	cases := []struct {
		name    string
		code    int
		err     error
		section string
		reason  string
	}{
		{"ok", 200, nil, "", ""},
		{"404", 404, nil, "Dead", "HTTP 404"},
		{"410", 410, nil, "Dead", "HTTP 410"},
		{"401", 401, nil, "Could not check", "HTTP 401"},
		{"403", 403, nil, "Could not check", "HTTP 403"},
		{"429", 429, nil, "Could not check", "HTTP 429"},
		{"451", 451, nil, "Could not check", "HTTP 451"},
		{"500", 500, nil, "Could not check", "HTTP 500"},
		{"timeout", 0, timeoutErr{}, "Could not check", "timed out"},
		{"nxdomain", 0, &net.DNSError{Err: "no such host", IsNotFound: true}, "Domain did not resolve", "no such host"},
		{"dns server down", 0, &net.DNSError{Err: "server misbehaving"}, "Could not check", "DNS"},
		{"reset", 0, errors.New("connection reset @someone"), "Could not check", "connection"},
		{"tls", 0, errors.New("tls: handshake failure"), "Could not check", "TLS"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := &http.Client{Transport: rt(func(*http.Request) (*http.Response, error) {
				if c.err != nil {
					return nil, c.err
				}
				return resp(c.code, ""), nil
			})}
			r := run(t, client, "https://api.invalid", project("x", "https://x.invalid/a"))
			md := r.Markdown()
			want := 0
			if c.section == "Dead" || c.section == "Domain did not resolve" {
				want = 1
			}
			if r.Findings() != want {
				t.Errorf("findings %d, want %d\n%s", r.Findings(), want, md)
			}
			if c.section == "" {
				if !strings.Contains(md, "No findings") {
					t.Error(md)
				}
				return
			}
			got := block(md, c.section)
			for _, s := range []string{"`entries/projects/x.yaml`", "<https://x.invalid/a>", c.reason} {
				if !strings.Contains(got, s) {
					t.Errorf("missing %q in %s:\n%s", s, c.section, md)
				}
			}
			if strings.Contains(md, "@") {
				t.Error("remote text in the report:", md)
			}
		})
	}
}

// api serves /repos/<owner>/<repo> from repos.
func api(t *testing.T, repos map[string]map[string]any) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v, ok := repos[strings.TrimPrefix(r.URL.Path, "/repos/")]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(v)
	}))
	t.Cleanup(s.Close)
	return s
}

func repo(name, spdx string, archived bool, pushed time.Time) map[string]any {
	m := map[string]any{"full_name": name, "archived": archived, "pushed_at": pushed.Format(time.RFC3339), "license": nil}
	if spdx != "" {
		m["license"] = map[string]any{"spdx_id": spdx}
	}
	return m
}

func TestRepositories(t *testing.T) {
	old := now.Add(-366 * 24 * time.Hour)
	s := api(t, map[string]map[string]any{
		"o/archived": repo("o/archived", "MIT", true, old),
		"o/inactive": repo("o/inactive", "MIT", false, old),
		"o/edge":     repo("o/edge", "MIT", false, now.Add(-365*24*time.Hour)),
		"o/changed":  repo("o/changed", "BUSL-1.1", false, now),
		"o/either":   repo("o/either", "Apache-2.0", false, now),
		"o/suffix":   repo("o/suffix", "GPL-3.0", false, now),
		"o/other":    repo("o/other", "NOASSERTION", false, now),
		"o/custom":   repo("o/custom", "MIT", false, now),
		"o/file":     repo("o/file", "Apache-2.0", false, now),
		"o/closed":   repo("o/closed", "MIT", false, now),
		"o/moved":    repo("new/home", "MIT", false, now),
		"O/Case":     repo("o/case", "MIT", false, now),
		"o/nulls":    {"pushed_at": nil, "license": nil},
		"o/evil":     repo("@someone", "MIT", false, now),
		"o/badtime":  {"pushed_at": "yesterday"},
	})
	closed := repoEntry("closed", "o/closed", "")
	closed.ReviewedAt = "2026-12-25"
	file := repoEntry("file", "o/file", "MIT")
	file.LicenseFile = "a/LICENSE"
	elsewhere := project("elsewhere", s.URL+"/repos/o/edge")
	elsewhere.Repo = "https://gitlab.invalid/o/x"
	client := &http.Client{Transport: rt(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "gitlab.invalid" {
			return resp(200, ""), nil
		}
		return http.DefaultTransport.RoundTrip(r)
	})}
	r := run(t, client, s.URL,
		repoEntry("archived", "o/archived", "MIT"), repoEntry("inactive", "o/inactive", "MIT"),
		repoEntry("edge", "o/edge", "MIT"), repoEntry("changed", "o/changed", "MIT"),
		repoEntry("either", "o/either", "MIT OR Apache-2.0"), repoEntry("suffix", "o/suffix", "GPL-3.0-or-later"),
		repoEntry("other", "o/other", "MIT"), repoEntry("custom", "o/custom", "custom"), file, closed,
		repoEntry("moved", "o/moved", "MIT"), repoEntry("case", "O/Case", "MIT"), repoEntry("nulls", "o/nulls", "MIT"),
		repoEntry("gone", "o/gone", "MIT"), repoEntry("evil", "o/evil", "MIT"), repoEntry("badtime", "o/badtime", "MIT"),
		elsewhere,
	)
	md := r.Markdown()
	want := map[string][]string{
		"Archived":        {"archived.yaml"},
		"Inactive":        {"inactive.yaml"},
		"License changed": {"changed.yaml", "closed.yaml"},
		"Renamed":         {"moved.yaml"},
		"Dead":            {"gone.yaml"},
		"Could not check": {"badtime.yaml", "evil.yaml"},
		"Not on GitHub":   {"elsewhere.yaml"},
	}
	for title, files := range want {
		got := block(md, title)
		if n := strings.Count(got, "\n- "); n != len(files) {
			t.Errorf("%s: %d lines, want %d:\n%s", title, n, len(files), got)
		}
		for _, f := range files {
			if !strings.Contains(got, f) {
				t.Errorf("%s: missing %s:\n%s", title, f, md)
			}
		}
	}
	if !strings.Contains(md, "`new/home`") || !strings.Contains(md, "`BUSL-1.1`") || strings.Contains(md, "@") {
		t.Error(md)
	}
	if !strings.Contains(md, "not on GitHub: archive, license and activity not checked") {
		t.Error(md)
	}
	if r.Findings() != 6 {
		t.Errorf("findings %d\n%s", r.Findings(), md)
	}
}

func TestNotReviewed(t *testing.T) {
	ok := &http.Client{Transport: rt(func(*http.Request) (*http.Response, error) { return resp(200, ""), nil })}
	mk := func(slug, date string) entry.Entry {
		e := project(slug, "https://"+slug+".invalid")
		e.License, e.ReviewedAt = "", date
		return e
	}
	day := func(n int) string { return now.AddDate(0, 0, -n).Format("2006-01-02") }
	openOld := project("open", "https://open.invalid")
	openOld.ReviewedAt = day(400)
	r := run(t, ok, "https://api.invalid", mk("d90", day(90)), mk("d91", day(91)), mk("today", day(0)), mk("future", day(-1)), openOld)
	got := block(r.Markdown(), "Not reviewed")
	if r.Findings() != 2 || !strings.Contains(got, "d91.yaml") || !strings.Contains(got, "future.yaml") {
		t.Fatal(r.Findings(), r.Markdown())
	}
}

func TestLimits(t *testing.T) {
	var cur, peak atomic.Int32
	var mu sync.Mutex
	hits := map[string]int{}
	gate := make(chan struct{})
	var once sync.Once
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := cur.Add(1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()
		if n == 3 {
			once.Do(func() { close(gate) })
		}
		<-gate
		if strings.HasPrefix(r.URL.Path, "/repos/") {
			_, _ = io.WriteString(w, `{"archived":true,"pad":"`+strings.Repeat("x", 2<<20)+`"}`)
		}
		cur.Add(-1)
	}))
	t.Cleanup(s.Close)
	var entries []entry.Entry
	for i := range 12 {
		entries = append(entries, project(fmt.Sprintf("p%d", i), fmt.Sprintf("%s/%d", s.URL, i%9)))
	}
	big := repoEntry("big", "o/big", "MIT")
	big.URL = s.URL + "/site"
	again := repoEntry("again", "O/Big", "MIT")
	again.URL = "https://github.com/o/big/"
	entries = append(entries, big, again)
	r := Run(context.Background(), entries, Options{Client: s.Client(), APIBase: s.URL, Now: now, Workers: 3, Timeout: time.Minute})
	if peak.Load() != 3 {
		t.Errorf("peak %d", peak.Load())
	}
	if len(hits) != 11 {
		t.Errorf("paths %v", hits)
	}
	for p, n := range hits {
		if n != 1 {
			t.Errorf("%s fetched %d times", p, n)
		}
	}
	md := r.Markdown()
	if r.Findings() != 0 || !strings.Contains(block(md, "Could not check"), "larger than 1 MiB") {
		t.Error(md)
	}
}

func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(s.Close)
	t.Cleanup(func() { close(release) })
	r := Run(context.Background(), []entry.Entry{project("a", s.URL+"/a"), project("b", s.URL+"/b")},
		Options{Client: s.Client(), APIBase: s.URL, Now: now, Workers: 1, Timeout: 50 * time.Millisecond})
	got := block(r.Markdown(), "Could not check")
	if !strings.Contains(got, "a.yaml") || !strings.Contains(got, "b.yaml") || !strings.Contains(got, "timed out") {
		t.Fatal(r.Markdown())
	}
}

func TestNewClientRefusesPrivate(t *testing.T) {
	var hit atomic.Bool
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit.Store(true) }))
	t.Cleanup(s.Close)
	c := NewClient()
	for _, u := range []string{s.URL, "http://10.0.0.1/", "http://192.168.1.1/", "http://172.16.0.1/",
		"http://169.254.169.254/", "http://100.64.0.1/", "http://0.0.0.0/", "http://224.0.0.1/"} {
		r := run(t, c, "https://api.invalid", project("x", u))
		if !strings.Contains(block(r.Markdown(), "Could not check"), "refused address") {
			t.Errorf("%s:\n%s", u, r.Markdown())
		}
	}
	// IPv6 goes to the guard directly: a machine without IPv6 never dials it.
	for _, a := range []string{"[::1]:80", "[::]:80", "[fd00::1]:80", "[fe80::1%eth0]:80", "[ff02::1]:80",
		"[::ffff:127.0.0.1]:80", "[::ffff:10.0.0.1]:80", "not an address",
		"0.1.2.3:80", "198.18.0.1:80", "198.19.255.255:80", "240.0.0.1:80", "255.255.255.255:80",
		"[64:ff9b::a00:1]:80", "[2002:7f00:1::1]:80", "[2002:a00:1::1%eth0]:80"} {
		if !errors.Is(guard("tcp", a, nil), errRefused) {
			t.Error("allowed", a)
		}
	}
	for _, a := range []string{"93.184.216.34:443", "100.128.0.1:443", "1.0.0.1:443", "198.17.255.255:443", "198.20.0.1:443", "[2606:4700::1111]:443"} {
		if err := guard("tcp", a, nil); err != nil {
			t.Error("refused", a)
		}
	}
	if hit.Load() {
		t.Error("the guard let a request through")
	}
	if tr, ok := c.Transport.(*http.Transport); !ok || tr.Proxy != nil || c.Timeout != 15*time.Second {
		t.Error("client settings")
	}
}

// A public first hop that redirects to a private address: the first request is
// served in memory, the rest goes through NewClient's transport and redirect cap.
func TestNewClientGuardsRedirects(t *testing.T) {
	var hit atomic.Bool
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit.Store(true) }))
	t.Cleanup(s.Close)
	c := NewClient()
	guarded := c.Transport
	hops := 0
	c.Transport = rt(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "public.invalid":
			out := resp(302, "")
			out.Header.Set("Location", s.URL)
			return out, nil
		case "loop.invalid":
			hops++
			out := resp(302, "")
			out.Header.Set("Location", "/again")
			return out, nil
		}
		return guarded.RoundTrip(r)
	})
	r := run(t, c, "https://api.invalid", project("x", "http://public.invalid/"))
	if hit.Load() || !strings.Contains(r.Markdown(), "refused address") {
		t.Error(r.Markdown())
	}
	r = run(t, c, "https://api.invalid", project("x", "http://loop.invalid/"))
	if hops != 6 || !strings.Contains(r.Markdown(), "too many redirects") {
		t.Error(hops, r.Markdown())
	}
}

func TestTokenGoesToAPIOnly(t *testing.T) {
	var mu sync.Mutex
	auth := map[string]string{}
	rec := func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		auth[r.URL.Path] = r.Header.Get("Authorization")
		mu.Unlock()
		_, _ = io.WriteString(w, "{}")
	}
	other := httptest.NewServer(http.HandlerFunc(rec))
	t.Cleanup(other.Close)
	apiSrv := httptest.NewServer(http.HandlerFunc(rec))
	t.Cleanup(apiSrv.Close)
	away := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		auth["first "+r.URL.Path] = r.Header.Get("Authorization")
		mu.Unlock()
		http.Redirect(w, r, other.URL+"/redirected", http.StatusMovedPermanently)
	}))
	t.Cleanup(away.Close)
	opts := Options{Client: &http.Client{}, APIBase: apiSrv.URL, Token: "secret", Now: now}
	a := repoEntry("a", "o/a", "MIT")
	a.URL = other.URL + "/site"
	Run(context.Background(), []entry.Entry{a}, opts)
	opts.APIBase = away.URL
	Run(context.Background(), []entry.Entry{repoEntry("b", "o/away", "MIT")}, opts)
	if auth["/repos/o/a"] != "Bearer secret" || auth["first /repos/o/away"] != "Bearer secret" {
		t.Error("the API got no token", auth)
	}
	if auth["/site"] != "" || auth["/redirected"] != "" {
		t.Error("the token left the API", auth)
	}
}

func TestCut(t *testing.T) {
	gone := &http.Client{Transport: rt(func(*http.Request) (*http.Response, error) { return resp(404, ""), nil })}
	var entries []entry.Entry
	for i := range 1500 {
		entries = append(entries, project(fmt.Sprintf("p%04d", i), fmt.Sprintf("https://x.invalid/%d", i)))
	}
	r := run(t, gone, "https://api.invalid", entries...)
	md := r.Markdown()
	shown := strings.Count(md, "\n- ")
	if len(md) > 60000 || !strings.Contains(md, fmt.Sprintf("and %d more", 1500-shown)) || r.Findings() != 1500 {
		t.Fatal(len(md), shown, md[len(md)-200:])
	}
	if strings.Index(md, "p0001.yaml") > strings.Index(md, "p0002.yaml") {
		t.Error("not sorted")
	}
}

func TestReportSaysWhatWasNotChecked(t *testing.T) {
	limited := &http.Client{Transport: rt(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "gone.invalid" {
			return resp(404, ""), nil
		}
		return resp(429, ""), nil
	})}
	a, b := project("a", "https://a.invalid"), project("b", "https://b.invalid")
	md := run(t, limited, "https://api.invalid", a, b).Markdown()
	if strings.Contains(md, "No findings.") || !strings.Contains(md, "No findings so far: 2 could not be checked.") {
		t.Error(md)
	}
	md = run(t, limited, "https://api.invalid", a, project("g", "https://gone.invalid")).Markdown()
	if strings.Contains(md, "No findings") || !strings.Contains(md, "\n1 could not be checked.\n") {
		t.Error(md)
	}
}
