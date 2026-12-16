package main

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContentSecurityPolicyHashesInlineScripts(t *testing.T) {
	script := "\n      (function () { document.documentElement.dataset.theme = 'dark' })()\n    "
	html := []byte("<head><script>" + script + "</script><script type=\"module\" src=\"/assets/a.js\"></script></head>")
	sum := sha256.Sum256([]byte(script))
	csp := contentSecurityPolicy(html)
	if !strings.Contains(csp, "script-src 'self' 'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"';") {
		t.Fatalf("inline script not allowed by hash: %s", csp)
	}
	for _, part := range []string{"object-src 'none'", "frame-ancestors 'none'", "base-uri 'none'", "frame-src https://www.youtube.com"} {
		if !strings.Contains(csp, part) {
			t.Errorf("missing %q", part)
		}
	}
	if strings.Contains(csp, "unsafe-eval") || strings.Contains(contentSecurityPolicy(nil), "sha256-") {
		t.Errorf("unexpected script sources: %s", contentSecurityPolicy(nil))
	}
}

func TestStaticFiles(t *testing.T) {
	root := t.TempDir()
	posters, dist := filepath.Join(root, "posters"), filepath.Join(root, "dist")
	for _, d := range []string{posters, filepath.Join(dist, "assets"), filepath.Join(posters, "sub")} {
		os.MkdirAll(d, 0o755)
	}
	os.WriteFile(filepath.Join(posters, "item-1-lg.jpg"), []byte("\xff\xd8\xff poster"), 0o644)
	os.WriteFile(filepath.Join(posters, ".hidden"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(root, "secret.txt"), []byte("secret"), 0o644)
	os.WriteFile(filepath.Join(dist, "index.html"), []byte("<html>app</html>"), 0o644)
	os.WriteFile(filepath.Join(dist, "assets", "a.js"), []byte("console.log(1)"), 0o644)

	mux := http.NewServeMux()
	mux.HandleFunc("/posters/", servePosters(posters))
	mux.HandleFunc("/", serveApp(dist))
	app := securityHeaders("default-src 'self'", mux)
	get := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://localhost/", nil)
		r.URL.Path = path // as sent, before any cleaning
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}

	if w := get("/posters/item-1-lg.jpg"); w.Code != 200 || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("poster: %d %v", w.Code, w.Header())
	}
	for _, p := range []string{"/posters/", "/posters/sub", "/posters/sub/", "/posters/.hidden", "/posters/missing.jpg"} {
		if w := get(p); w.Code != 404 || strings.Contains(w.Body.String(), "item-1-lg.jpg") {
			t.Errorf("%s: %d %q", p, w.Code, w.Body.String())
		}
	}
	if w := get("/assets/a.js"); w.Body.String() != "console.log(1)" {
		t.Errorf("asset: %q", w.Body.String())
	}
	for _, p := range []string{"/", "/movie/dune-2021", "/assets/"} {
		w := get(p)
		if w.Body.String() != "<html>app</html>" {
			t.Errorf("%s served %q, want the app", p, w.Body.String())
		}
		for _, h := range []string{"Content-Security-Policy", "X-Frame-Options", "Referrer-Policy"} {
			if w.Header().Get(h) == "" {
				t.Errorf("%s: missing %s", p, h)
			}
		}
	}

	// The mux cleans ".." before these handlers run; they must hold without it.
	direct := func(h http.HandlerFunc, path string) string {
		r := httptest.NewRequest("GET", "http://localhost/", nil)
		r.URL.Path = path
		w := httptest.NewRecorder()
		h(w, r)
		return w.Body.String()
	}
	for _, p := range []string{"/posters/../secret.txt", "/posters/..", "/posters/sub/../../secret.txt"} {
		if body := direct(servePosters(posters), p); strings.Contains(body, "secret") {
			t.Errorf("poster handler served %s", p)
		}
	}
	for _, p := range []string{"/../secret.txt", "/../../../../etc/passwd", "/assets/../../secret.txt"} {
		if body := direct(serveApp(dist), p); strings.Contains(body, "secret") || strings.Contains(body, "root:") {
			t.Errorf("app handler served %q for %s", body, p)
		}
	}
}
