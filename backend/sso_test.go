package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testPublicURL    = "https://vidi.example.com"
	testRedirectHost = "old-vidi.example.com"
)

func testSSO(t *testing.T) ssoConfig {
	t.Helper()
	values := map[string]string{"SSO_ENABLED": "1", "SSO_JWT_SECRET": strings.Repeat("test-secret-", 4), "SSO_ISSUER": "https://login.example/application/o/vidi/", "SSO_AUDIENCE": "vidi", "SSO_PUBLIC_URL": testPublicURL, "SSO_REDIRECT_HOST": testRedirectHost}
	c, err := loadSSOConfig(func(k string) string { return values[k] })
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func testClaims(c ssoConfig) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{Issuer: c.issuer, Audience: jwt.ClaimStrings{c.audience}, Subject: "user-123", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}
}
func signSSO(t *testing.T, c ssoConfig, claims jwt.Claims, method jwt.SigningMethod, key any) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
func probeSSO(c ssoConfig, method, target string, headers http.Header) *httptest.ResponseRecorder {
	// No database, production files, listening sockets or background jobs.
	handler := c.wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	r := httptest.NewRequest(method, target, nil)
	if headers != nil {
		r.Header = headers
	}
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}
func TestSSOJWT(t *testing.T) {
	c := testSSO(t)
	cases := []struct {
		name   string
		change func(*jwt.RegisteredClaims)
		method jwt.SigningMethod
		key    any
		want   int
	}{
		{"valid", nil, jwt.SigningMethodHS256, c.secret, 204},
		{"forged", nil, jwt.SigningMethodHS256, []byte(strings.Repeat("wrong", 12)), 401},
		{"expired", func(cl *jwt.RegisteredClaims) { cl.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute)) }, jwt.SigningMethodHS256, c.secret, 401},
		{"missing exp", func(cl *jwt.RegisteredClaims) { cl.ExpiresAt = nil }, jwt.SigningMethodHS256, c.secret, 401},
		{"wrong aud", func(cl *jwt.RegisteredClaims) { cl.Audience = jwt.ClaimStrings{"other"} }, jwt.SigningMethodHS256, c.secret, 401},
		{"missing aud", func(cl *jwt.RegisteredClaims) { cl.Audience = nil }, jwt.SigningMethodHS256, c.secret, 401},
		{"wrong iss", func(cl *jwt.RegisteredClaims) { cl.Issuer = "other" }, jwt.SigningMethodHS256, c.secret, 401},
		{"missing iss", func(cl *jwt.RegisteredClaims) { cl.Issuer = "" }, jwt.SigningMethodHS256, c.secret, 401},
		{"missing sub", func(cl *jwt.RegisteredClaims) { cl.Subject = "" }, jwt.SigningMethodHS256, c.secret, 401},
		{"blank sub", func(cl *jwt.RegisteredClaims) { cl.Subject = " \t" }, jwt.SigningMethodHS256, c.secret, 401},
		{"wrong alg", nil, jwt.SigningMethodHS384, c.secret, 401},
		{"none alg", nil, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, 401},
		{"future nbf", func(cl *jwt.RegisteredClaims) { cl.NotBefore = jwt.NewNumericDate(time.Now().Add(time.Hour)) }, jwt.SigningMethodHS256, c.secret, 401},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cl := testClaims(c)
			if tc.change != nil {
				tc.change(&cl)
			}
			token := signSSO(t, c, cl, tc.method, tc.key)
			for _, header := range []string{proxyJWTHeader, "Authorization"} {
				value := token
				if header == "Authorization" {
					value = "Bearer " + token
				}
				w := probeSSO(c, "GET", testPublicURL+"/api/items", http.Header{header: []string{value}})
				if w.Code != tc.want {
					t.Errorf("%s: got %d want %d", header, w.Code, tc.want)
				}
			}
		})
	}
	for _, path := range []string{"/", "/movie/deep-link?tab=notes", "/api/items", "/posters/private.jpg", "/assets/app.js", "/favicon.svg", "/oauth2/start", "/deploy"} {
		for _, method := range []string{"GET", "HEAD", "OPTIONS", "POST"} {
			w := probeSSO(c, method, testPublicURL+path, http.Header{"X-Forwarded-User": []string{"admin"}, "X-Forwarded-Email": []string{"admin@example.com"}, "X-Forwarded-For": []string{"127.0.0.1"}})
			if w.Code != 401 {
				t.Errorf("ungated %s %s: %d", method, path, w.Code)
			}
			if w.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Error("wildcard CORS enabled")
			}
		}
	}
	raw := signSSO(t, c, testClaims(c), jwt.SigningMethodHS256, c.secret)
	for _, h := range []http.Header{
		{proxyJWTHeader: []string{"malformed"}},
		{proxyJWTHeader: []string{raw, raw}},
		{"Authorization": []string{"Bearer " + raw, "Bearer " + raw}},
		{proxyJWTHeader: []string{raw}, "Authorization": []string{"Bearer " + raw}},
	} {
		if w := probeSSO(c, "GET", testPublicURL, h); w.Code != 401 {
			t.Errorf("ambiguous/malformed credentials accepted: %d", w.Code)
		}
	}
}
func TestSSOMalformedClaims(t *testing.T) {
	c := testSSO(t)
	for _, sub := range []any{nil, 123, []string{"user-123"}, map[string]string{"user": "123"}} {
		claims := jwt.MapClaims{"iss": c.issuer, "aud": c.audience, "exp": time.Now().Add(time.Hour).Unix(), "sub": sub}
		raw := signSSO(t, c, claims, jwt.SigningMethodHS256, c.secret)
		if w := probeSSO(c, "GET", testPublicURL, http.Header{proxyJWTHeader: []string{raw}}); w.Code != 401 {
			t.Errorf("malformed subject %T accepted: %d", sub, w.Code)
		}
	}
}

func TestSSOOrigin(t *testing.T) {
	c := testSSO(t)
	raw := signSSO(t, c, testClaims(c), jwt.SigningMethodHS256, c.secret)
	for _, method := range []string{"POST", "PATCH", "PUT", "DELETE"} {
		for _, tc := range []struct {
			origins []string
			want    int
		}{
			{nil, 204}, {[]string{testPublicURL}, 204}, {[]string{"https://evil.example"}, 403},
			{[]string{"null"}, 403}, {[]string{""}, 403}, {[]string{testPublicURL, testPublicURL}, 403},
			{[]string{"https://vidi.example.com.evil.example"}, 403}, {[]string{"http://vidi.example.com"}, 403},
			{[]string{"https://old-vidi.example.com"}, 403}, {[]string{testPublicURL + "/"}, 403},
		} {
			h := http.Header{"Authorization": []string{"Bearer " + raw}}
			if tc.origins != nil {
				h["Origin"] = tc.origins
			}
			if w := probeSSO(c, method, testPublicURL+"/api/items", h); w.Code != tc.want {
				t.Errorf("%s Origin %v: got %d want %d", method, tc.origins, w.Code, tc.want)
			}
		}
	}
	if w := probeSSO(c, "GET", testPublicURL, http.Header{"Authorization": []string{"Bearer " + raw}, "Origin": []string{"https://evil.example"}}); w.Code != 204 {
		t.Errorf("safe method rejected: %d", w.Code)
	}
}
func TestSSOCanonical(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		c := testSSO(t)
		c.enabled = enabled
		if !enabled {
			c.open = openGuard{hosts: map[string]bool{testRedirectHost: true}}
			for _, method := range []string{"GET", "HEAD", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"} {
				w := probeSSO(c, method, "https://"+testRedirectHost+"/movie/a%2Fb?tab=notes", nil)
				if w.Code != 204 || w.Header().Get("Location") != "" {
					t.Errorf("redirect host acted on with sign-in off for %s: %d %q", method, w.Code, w.Header().Get("Location"))
				}
			}
			continue
		}
		for _, method := range []string{"GET", "HEAD"} {
			for _, path := range []string{"/movie/a%2Fb?tab=notes&x=a%2Bb", "//evil.example/path?next=https%3A%2F%2Fevil.example", "/discover?"} {
				w := probeSSO(c, method, "https://"+testRedirectHost+path, nil)
				if w.Code != 308 || w.Header().Get("Location") != testPublicURL+path {
					t.Errorf("canonical %s: %d %q", path, w.Code, w.Header().Get("Location"))
				}
			}
		}
		for _, method := range []string{"POST", "PATCH", "PUT", "DELETE", "OPTIONS"} {
			w := probeSSO(c, method, "https://"+testRedirectHost+"/api/items", nil)
			if w.Code != 421 || w.Header().Get("Location") != "" {
				t.Errorf("unsafe legacy %s: %d", method, w.Code)
			}
		}
		for _, host := range []string{testRedirectHost + ".evil.example", testRedirectHost + ":443", "other.example"} {
			w := probeSSO(c, "GET", "https://"+host+"/deep", http.Header{"X-Forwarded-Host": []string{testRedirectHost}})
			if w.Header().Get("Location") != "" {
				t.Errorf("inexact host redirected: %s", host)
			}
		}
	}
}
func TestSSODisabled(t *testing.T) {
	c, err := loadSSOConfig(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	// With sign-in off the open-mode guard takes over (see open_guard_test.go).
	for method, want := range map[string]int{"GET": 403, "OPTIONS": 204, "POST": 403} {
		w := probeSSO(c, method, "http://localhost:8794/api/items", http.Header{"Origin": []string{"https://evil.example"}})
		if w.Code != want || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s from another site: got %d want %d, CORS %q", method, w.Code, want, w.Header().Get("Access-Control-Allow-Origin"))
		}
	}
	if w := probeSSO(c, "POST", "http://localhost:8794/api/items", nil); w.Code != 204 {
		t.Errorf("script without sign-in rejected: %d", w.Code)
	}
	if w := probeSSO(c, "GET", testPublicURL+"/api/items", nil); w.Code != 403 {
		t.Errorf("unlisted hostname answered: %d", w.Code)
	}
}
func TestSSOConfig(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values map[string]string
	}{
		{"short secret", map[string]string{"SSO_JWT_SECRET": strings.Repeat("x", 31)}},
		{"blank secret", map[string]string{"SSO_JWT_SECRET": strings.Repeat(" ", 32)}},
		{"missing issuer", map[string]string{"SSO_ISSUER": ""}},
		{"missing audience", map[string]string{"SSO_AUDIENCE": ""}},
		{"invalid switch", map[string]string{"SSO_ENABLED": "true"}},
		{"insecure URL", map[string]string{"SSO_PUBLIC_URL": "http://vidi.example.com"}},
		{"path URL", map[string]string{"SSO_PUBLIC_URL": testPublicURL + "/login"}},
		{"credentials URL", map[string]string{"SSO_PUBLIC_URL": "https://user@vidi.example.com"}},
		{"query URL", map[string]string{"SSO_PUBLIC_URL": testPublicURL + "?x=1"}},
		{"missing URL", map[string]string{"SSO_PUBLIC_URL": ""}},
		{"redirect host with scheme", map[string]string{"SSO_REDIRECT_HOST": "https://old.example.com"}},
		{"redirect host with port", map[string]string{"SSO_REDIRECT_HOST": "old.example.com:443"}},
		{"redirect host with path", map[string]string{"SSO_REDIRECT_HOST": "old.example.com/x"}},
		{"redirect host equals public host", map[string]string{"SSO_REDIRECT_HOST": "vidi.example.com"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]string{"SSO_ENABLED": "1", "SSO_JWT_SECRET": strings.Repeat("x", 32), "SSO_ISSUER": "issuer", "SSO_AUDIENCE": "audience", "SSO_PUBLIC_URL": testPublicURL}
			for k, v := range tc.values {
				values[k] = v
			}
			if _, err := loadSSOConfig(func(k string) string { return values[k] }); err == nil {
				t.Error("invalid configuration accepted")
			}
		})
	}
	t.Setenv("HOST", "")
	if got := appAddress(); got != "127.0.0.1:8794" {
		t.Fatal(got)
	}
	t.Setenv("HOST", "0.0.0.0")
	if got := appAddress(); got != "0.0.0.0:8794" {
		t.Fatal(got)
	}
	t.Setenv("HOST", "::1")
	if got := appAddress(); got != "[::1]:8794" {
		t.Fatal(got)
	}
}

func TestSSOWithoutRedirectHost(t *testing.T) {
	values := map[string]string{"SSO_ENABLED": "1", "SSO_JWT_SECRET": strings.Repeat("x", 32), "SSO_ISSUER": "issuer", "SSO_AUDIENCE": "audience", "SSO_PUBLIC_URL": testPublicURL + "/"}
	c, err := loadSSOConfig(func(k string) string { return values[k] })
	if err != nil || c.publicURL != testPublicURL || c.redirectHost != "" {
		t.Fatalf("valid configuration rejected or changed: %+v %v", c, err)
	}
	if w := probeSSO(c, "GET", "https://"+testRedirectHost+"/deep", nil); w.Code != 401 || w.Header().Get("Location") != "" {
		t.Errorf("redirected without SSO_REDIRECT_HOST: %d %q", w.Code, w.Header().Get("Location"))
	}
}
