package check

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	userAgent  = "awesome-ai-check"
	maxPage    = 4 << 10
	maxAPIBody = 1 << 20
)

// What the API may put in a report: nothing else it sends is printed.
var (
	fullNameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)
	spdxRe     = regexp.MustCompile(`^[A-Za-z0-9.+-]+$`)
)

// repoInfo is what the check reads about a repository. A missing value is
// unknown.
type repoInfo struct {
	fullName, license string
	archived          bool
	pushed            time.Time
}

// result of one fetch. problem is empty when it worked; its text is fixed
// here, never taken from the other side.
type result struct {
	section section
	problem string
	repo    repoInfo
}

func (r result) failed() bool { return r.problem != "" }

func unchecked(reason string) result { return result{section: couldNot, problem: reason} }

type fetcher struct {
	client           *http.Client
	apiBase, apiHost string
	token            string
}

func newFetcher(o Options) fetcher {
	f := fetcher{apiBase: strings.TrimRight(o.APIBase, "/"), token: o.Token}
	if u, err := url.Parse(f.apiBase); err == nil {
		f.apiHost = u.Scheme + "://" + u.Host
	}
	// A copy, so the caller's client is left alone. A redirect away from the
	// API loses the token, which net/http would keep for another port.
	c := *o.Client
	next := c.CheckRedirect
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme+"://"+req.URL.Host != f.apiHost {
			req.Header.Del("Authorization")
		}
		if next != nil {
			return next(req, via)
		}
		return capRedirects(req, via)
	}
	f.client = &c
	return f
}

func (f fetcher) fetch(ctx context.Context, t target) result {
	addr := t.url
	if t.repo != "" {
		addr = f.apiBase + "/repos/" + t.repo
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return unchecked("bad URL")
	}
	req.Header.Set("User-Agent", userAgent)
	if t.repo != "" {
		req.Header.Set("Accept", "application/vnd.github+json")
		if f.token != "" {
			req.Header.Set("Authorization", "Bearer "+f.token)
		}
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return failure(err)
	}
	defer func() { _ = resp.Body.Close() }()
	status := "HTTP " + strconv.Itoa(resp.StatusCode)
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return result{section: dead, problem: status}
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return unchecked(status)
	case t.repo == "":
		// Reading a little lets the connection be reused for small pages.
		_, _ = io.CopyN(io.Discard, resp.Body, maxPage)
		return result{}
	}
	return readRepo(resp.Body)
}

func readRepo(body io.Reader) result {
	data, err := io.ReadAll(io.LimitReader(body, maxAPIBody+1))
	if err != nil {
		return failure(err)
	}
	if len(data) > maxAPIBody {
		return unchecked("API response larger than 1 MiB")
	}
	var v struct {
		FullName string    `json:"full_name"`
		Archived bool      `json:"archived"`
		PushedAt time.Time `json:"pushed_at"`
		License  *struct {
			SPDX string `json:"spdx_id"`
		} `json:"license"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return unchecked("bad API response")
	}
	info := repoInfo{fullName: v.FullName, archived: v.Archived, pushed: v.PushedAt}
	if v.License != nil && v.License.SPDX != "NOASSERTION" {
		info.license = v.License.SPDX
	}
	if (info.fullName != "" && !fullNameRe.MatchString(info.fullName)) || (info.license != "" && !spdxRe.MatchString(info.license)) {
		return unchecked("bad API response")
	}
	return result{repo: info}
}

// failure sorts a transport error.
func failure(err error) result {
	var (
		dns     *net.DNSError
		timeout interface{ Timeout() bool }
		cert    *tls.CertificateVerificationError
		host    x509.HostnameError
	)
	switch {
	case errors.Is(err, errRefused):
		return unchecked("refused address")
	case errors.Is(err, errRedirects):
		return unchecked("too many redirects")
	case errors.Is(err, context.Canceled), errors.As(err, &timeout) && timeout.Timeout():
		return unchecked("timed out")
	case errors.As(err, &dns) && dns.IsNotFound:
		return result{section: unresolved, problem: "no such host"}
	case errors.As(err, &dns):
		return unchecked("DNS lookup failed")
	case errors.As(err, &cert), errors.As(err, &host), strings.Contains(err.Error(), "tls: "), strings.Contains(err.Error(), "x509: "):
		return unchecked("TLS error")
	}
	return unchecked("connection error")
}
