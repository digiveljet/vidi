package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func testOpenGuard(t *testing.T, allowed string) openGuard {
	t.Helper()
	g, err := loadOpenGuard(func(k string) string {
		if k == "VIDI_ALLOWED_HOSTS" {
			return allowed
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func probeOpen(g openGuard, method, target string, headers http.Header) *httptest.ResponseRecorder {
	handler := g.wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) }))
	r := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		r.Header[k] = v
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func TestOpenGuardHosts(t *testing.T) {
	g := testOpenGuard(t, "vidi.example.com, Media.Example.org.")
	for host, want := range map[string]int{
		"localhost:8794":           202,
		"127.0.0.1:8794":           202,
		"192.168.1.20:8794":        202,
		"[::1]:8794":               202,
		"[fd00::5]":                202,
		"nas:8794":                 202,
		"nas.local:8794":           202,
		"vidi.internal":            202,
		"vidi.home.arpa:8794":      202,
		"app.localhost:5173":       202,
		"LOCALHOST.:8794":          202,
		"vidi.example.com":         202,
		"VIDI.example.com:8443":    202,
		"media.example.org":        202,
		"attacker.example:8794":    403,
		"evil.vidi.example.com":    403,
		"vidi.example.com.evil.io": 403,
		"localhost.evil.io:8794":   403,
		"notlocal:8794.evil.io":    403,
	} {
		// Set the header directly: a client can send text no URL would parse to.
		handler := g.wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) }))
		r := httptest.NewRequest("GET", "/api/items", nil)
		r.Host = host
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("Host %q: got %d want %d", host, w.Code, want)
		}
	}
}

func TestOpenGuardNeverSendsCORS(t *testing.T) {
	g := testOpenGuard(t, "")
	evil := http.Header{"Origin": {"https://evil.example"}, "Access-Control-Request-Method": {"DELETE"}}
	for _, method := range []string{"GET", "OPTIONS", "POST"} {
		w := probeOpen(g, method, "http://localhost:8794/api/items", evil)
		for name := range w.Header() {
			if len(name) > 15 && name[:15] == "Access-Control-" {
				t.Errorf("%s sent %s", method, name)
			}
		}
		if w.Header().Get("X-Robots-Tag") == "" {
			t.Errorf("%s lost X-Robots-Tag", method)
		}
	}
	if w := probeOpen(g, "OPTIONS", "http://localhost:8794/api/items/1", evil); w.Code != 204 {
		t.Errorf("preflight reached the app: %d", w.Code)
	}
}

func TestOpenGuardMutations(t *testing.T) {
	g := testOpenGuard(t, "vidi.example.com")
	for _, tc := range []struct {
		name, target string
		headers      http.Header
		want         int
	}{
		{"script without browser headers", "http://localhost:8794", nil, 202},
		{"same origin by fetch metadata", "http://localhost:8794", http.Header{"Sec-Fetch-Site": {"same-origin"}, "Origin": {"http://localhost:8794"}}, 202},
		{"typed address", "http://localhost:8794", http.Header{"Sec-Fetch-Site": {"none"}}, 202},
		{"same origin by Origin on a LAN address", "http://192.168.1.20:8794", http.Header{"Origin": {"http://192.168.1.20:8794"}}, 202},
		{"dev proxy keeps Host", "http://localhost:5173", http.Header{"Origin": {"http://localhost:5173"}}, 202},
		{"proxy replaced Host, origin is listed", "http://127.0.0.1:8794", http.Header{"Origin": {"https://vidi.example.com"}}, 202},
		{"proxy replaced Host over TLS", "http://127.0.0.1:8794", http.Header{"Sec-Fetch-Site": {"same-origin"}, "Origin": {"https://unlisted.example"}}, 202},
		{"cross site by fetch metadata", "http://localhost:8794", http.Header{"Sec-Fetch-Site": {"cross-site"}, "Origin": {"https://evil.example"}}, 403},
		{"sibling site", "http://vidi.example.com", http.Header{"Sec-Fetch-Site": {"same-site"}, "Origin": {"https://evil.example.com"}}, 403},
		{"cross site by Origin", "http://192.168.1.20:8794", http.Header{"Origin": {"https://evil.example"}}, 403},
		{"another port is another origin", "http://192.168.1.20:8794", http.Header{"Origin": {"http://192.168.1.20:9000"}}, 403},
		{"opaque origin", "http://192.168.1.20:8794", http.Header{"Origin": {"null"}}, 403},
		{"duplicate origins", "http://192.168.1.20:8794", http.Header{"Origin": {"http://192.168.1.20:8794", "https://evil.example"}}, 403},
	} {
		for _, method := range []string{"POST", "PATCH", "PUT", "DELETE"} {
			if w := probeOpen(g, method, tc.target+"/api/items/1", tc.headers); w.Code != tc.want {
				t.Errorf("%s, %s: got %d want %d", tc.name, method, w.Code, tc.want)
			}
		}
	}
	// Another site may link to Vidi's pages and posters, but not call its API,
	// where even a read can spend OMDb or TMDB quota.
	crossSite := http.Header{"Sec-Fetch-Site": {"cross-site"}}
	for path, want := range map[string]int{"/api/search?q=a": 403, "/api/items": 403, "/": 202, "/movie/dune-2021": 202, "/posters/item-1-lg.jpg": 202} {
		if w := probeOpen(g, "GET", "http://localhost:8794"+path, crossSite); w.Code != want {
			t.Errorf("cross-site GET %s: got %d want %d", path, w.Code, want)
		}
	}
	if w := probeOpen(g, "GET", "http://192.168.1.20:8794/api/items", http.Header{"Origin": {"https://evil.example"}}); w.Code != 403 {
		t.Errorf("cross-origin fetch without fetch metadata: got %d", w.Code)
	}
	if w := probeOpen(g, "GET", "http://localhost:8794/api/items", http.Header{"Sec-Fetch-Site": {"same-origin"}}); w.Code != 202 {
		t.Errorf("same-origin GET: got %d", w.Code)
	}
}

func TestOpenGuardConfig(t *testing.T) {
	for _, bad := range []string{"https://vidi.example.com", "vidi.example.com:8794", "vidi.example.com/path", "user@vidi.example.com", "*.example.com", "[::1]", "two words"} {
		if _, err := loadOpenGuard(func(string) string { return bad }); err == nil {
			t.Errorf("VIDI_ALLOWED_HOSTS=%q accepted", bad)
		}
	}
	if g := testOpenGuard(t, " , "); len(g.hosts) != 0 {
		t.Errorf("empty entries kept: %v", g.hosts)
	}
}
