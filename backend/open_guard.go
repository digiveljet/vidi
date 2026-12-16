package main

// Without sign-in Vidi has no credential to check, so the browser's same-origin
// policy is all that stands between the library and any web page its owner
// visits. This guard keeps that policy intact in open mode: no CORS headers, no
// changes requested by another site, and no hostnames Vidi was not told about
// (DNS rebinding points an attacker's own domain at Vidi's address).

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
)

type openGuard struct {
	// hosts are the extra hostnames from VIDI_ALLOWED_HOSTS, lower-case, no port.
	hosts map[string]bool
}

// Names under these suffixes never resolve through public DNS, so no outside
// site can point one at Vidi.
var privateHostSuffixes = []string{".localhost", ".local", ".internal", ".home.arpa"}

func loadOpenGuard(getenv func(string) string) (openGuard, error) {
	g := openGuard{hosts: map[string]bool{}}
	for _, entry := range splitCSV(getenv("VIDI_ALLOWED_HOSTS")) {
		name := strings.ToLower(strings.TrimSuffix(entry, "."))
		u, err := url.Parse("http://" + name)
		if err != nil || u.Host != name || u.Port() != "" || strings.ContainsAny(name, "[]*@ ") {
			return g, fmt.Errorf("VIDI_ALLOWED_HOSTS must be a comma-separated list of hostnames without scheme, port or path; got %q", entry)
		}
		g.hosts[name] = true
	}
	return g, nil
}

// hostName returns the lower-case hostname of a Host header or URL host.
func hostName(hostport string) string {
	host := hostport
	if h, port, err := net.SplitHostPort(hostport); err == nil && strings.Trim(port, "0123456789") == "" {
		host = h
	}
	return strings.ToLower(strings.TrimSuffix(strings.Trim(host, "[]"), "."))
}

func (g openGuard) hostAllowed(hostport string) bool {
	name := hostName(hostport)
	if name == "" {
		return true // HTTP/1.0 without Host: never a browser.
	}
	if _, err := netip.ParseAddr(name); err == nil {
		return true
	}
	if name == "localhost" || !strings.Contains(name, ".") {
		return true
	}
	for _, suffix := range privateHostSuffixes {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return g.hosts[name]
}

// crossSite reports whether a browser sent this request on behalf of another
// site. Requests without browser headers (curl, scripts, the Apple apps) are not.
func (g openGuard) crossSite(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "none":
		return false
	case "":
		// Not sent over plain HTTP to a non-loopback address, or by older
		// browsers: fall back to Origin.
	default:
		return true
	}
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return false
	}
	if len(origins) != 1 {
		return true
	}
	u, err := url.Parse(origins[0])
	if err != nil || u.Host == "" {
		return true
	}
	// A proxy may replace Host with its upstream address, so an Origin on a
	// hostname the owner listed is also Vidi's own.
	return !strings.EqualFold(u.Host, r.Host) && !g.hosts[hostName(u.Host)]
}

var rejectedHostLog struct {
	sync.Mutex
	seen map[string]bool
}

// logRejectedHost tells the owner once per hostname, without letting a stream
// of bad requests fill the log.
func logRejectedHost(name string) {
	rejectedHostLog.Lock()
	defer rejectedHostLog.Unlock()
	if rejectedHostLog.seen == nil {
		rejectedHostLog.seen = map[string]bool{}
	}
	if rejectedHostLog.seen[name] || len(rejectedHostLog.seen) >= 20 {
		return
	}
	rejectedHostLog.seen[name] = true
	log.Printf("refused a request for host %q; if that is your address for Vidi, set VIDI_ALLOWED_HOSTS=%s", name, name)
}

func (g openGuard) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		if !g.hostAllowed(r.Host) {
			name := hostName(r.Host)
			logRejectedHost(name)
			http.Error(w, fmt.Sprintf("This Vidi is not set up to answer at %q. If that is your address for it, start Vidi with VIDI_ALLOWED_HOSTS=%s", name, name), http.StatusForbidden)
			return
		}
		if r.Method == http.MethodOptions {
			// Preflights get no CORS headers, so browsers refuse the cross-origin call.
			w.WriteHeader(http.StatusNoContent)
			return
		}
		// Reads from another site are refused too: the browser would withhold
		// the answer anyway, but a search or lookup still spends API quota.
		if !safeMethod(r.Method) && g.crossSite(r) {
			jsonErr(w, http.StatusForbidden, "Offsite mutation forbidden")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && g.crossSite(r) {
			jsonErr(w, http.StatusForbidden, "Offsite request forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}
