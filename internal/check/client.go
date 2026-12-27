package check

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"syscall"
	"time"
)

const (
	requestTimeout = 15 * time.Second
	maxRedirects   = 5
)

var (
	errRefused   = errors.New("check: refused address")
	errRedirects = errors.New("check: too many redirects")
	// reserved are the ranges to refuse that netip has no method for.
	reserved = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),     // "this network"
		netip.MustParsePrefix("100.64.0.0/10"), // carrier-grade NAT
		netip.MustParsePrefix("198.18.0.0/15"), // benchmarking
		netip.MustParsePrefix("240.0.0.0/4"),   // reserved, and broadcast
		netip.MustParsePrefix("64:ff9b::/96"),  // NAT64, which reaches IPv4
		netip.MustParsePrefix("2002::/16"),     // 6to4, which reaches IPv4
	}
)

// NewClient is the client for a real check: it refuses private addresses and
// caps redirects. It uses no proxy, so the guard sees the real address.
func NewClient() *http.Client {
	dialer := &net.Dialer{Timeout: requestTimeout, Control: guard}
	return &http.Client{
		Timeout:       requestTimeout,
		CheckRedirect: capRedirects,
		Transport: &http.Transport{
			Proxy:               nil,
			DialContext:         dialer.DialContext,
			ForceAttemptHTTP2:   true,
			MaxIdleConns:        100,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
		},
	}
}

// guard runs on every dial, redirects included, with the resolved address.
func guard(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return errRefused
	}
	// Prefix.Contains is false for an address with a zone.
	ip := ap.Addr().Unmap().WithZone("")
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsMulticast() ||
		slices.ContainsFunc(reserved, func(p netip.Prefix) bool { return p.Contains(ip) }) {
		return errRefused
	}
	return nil
}

func capRedirects(_ *http.Request, via []*http.Request) error {
	if len(via) > maxRedirects {
		return errRedirects
	}
	return nil
}
