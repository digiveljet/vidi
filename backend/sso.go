package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ssoConfig struct {
	enabled   bool
	secret    []byte
	issuer    string
	audience  string
	publicURL string
	// redirectHost is an optional old hostname whose GET/HEAD requests are
	// permanently redirected to publicURL (SSO_REDIRECT_HOST).
	redirectHost string
	// machineToken reports whether a token ID was issued by Vidi as a device
	// token and whether it has been revoked. Nil in tests that need no database.
	machineToken func(jti string) (known, revoked bool, err error)
	// open guards the app while sign-in is off (see open_guard.go).
	open openGuard
}

// devicePrefix marks the subject of device (machine) tokens minted by Vidi.
const devicePrefix = "device:"

// proxyJWTHeader is the header in which the sign-in proxy sends its signed
// assertion. It must be in canonical form (see http.CanonicalHeaderKey).
const proxyJWTHeader = "X-Vidi-Jwt"

// Read once at startup; never use token-controlled keys, algorithms, or URLs.
func loadSSOConfig(getenv func(string) string) (ssoConfig, error) {
	c := ssoConfig{}
	switch getenv("SSO_ENABLED") {
	case "", "0":
		return c, nil
	case "1":
		c.enabled = true
	default:
		return c, fmt.Errorf("SSO_ENABLED must be 0 or 1")
	}
	raw := getenv("SSO_PUBLIC_URL")
	if raw == "" {
		return c, fmt.Errorf("SSO_PUBLIC_URL is required when SSO is enabled")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawFragment != "" || (u.Path != "" && u.Path != "/") || strings.ContainsAny(raw, "\r\n\\") {
		return c, fmt.Errorf("SSO_PUBLIC_URL must be an HTTPS origin without credentials, query, or fragment")
	}
	c.publicURL = "https://" + u.Host
	if host := getenv("SSO_REDIRECT_HOST"); host != "" {
		h, err := url.Parse("https://" + host)
		if err != nil || h.Host != host || h.Port() != "" || h.User != nil || h.Path != "" || h.RawQuery != "" || h.Fragment != "" || host == u.Host {
			return c, fmt.Errorf("SSO_REDIRECT_HOST must be a bare hostname other than the SSO_PUBLIC_URL host")
		}
		c.redirectHost = host
	}
	secret := getenv("SSO_JWT_SECRET")
	if len([]rune(secret)) < 32 || strings.TrimSpace(secret) == "" {
		return c, fmt.Errorf("SSO_JWT_SECRET must contain at least 32 characters")
	}
	c.secret = []byte(secret)
	c.issuer, c.audience = getenv("SSO_ISSUER"), getenv("SSO_AUDIENCE")
	if strings.TrimSpace(c.issuer) == "" || strings.TrimSpace(c.audience) == "" {
		return c, fmt.Errorf("SSO_ISSUER and SSO_AUDIENCE are required when SSO is enabled")
	}
	return c, nil
}

func appAddress() string {
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, "8794")
}

func (c ssoConfig) validJWT(raw string) bool {
	_, ok := c.verifyJWT(raw)
	return ok
}

// verifyJWT checks the signature, algorithm, exp, iss, aud and a non-empty sub,
// and rejects device tokens that have been revoked.
func (c ssoConfig) verifyJWT(raw string) (*jwt.RegisteredClaims, bool) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("HS256 required")
		}
		return c.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer(c.issuer), jwt.WithAudience(c.audience))
	if err != nil || token == nil || !token.Valid || strings.TrimSpace(claims.Subject) == "" {
		return nil, false
	}
	issuedByVidi := claims.ID != "" && claims.Subject == devicePrefix+claims.ID
	if issuedByVidi && c.machineToken == nil {
		return nil, false
	}
	if claims.ID != "" && c.machineToken != nil {
		// Fail closed: a lookup error rejects the request rather than risk accepting a revoked token.
		known, revoked, err := c.machineToken(claims.ID)
		// Vidi records every token it issues, so one it has no record of was
		// issued against data that has since been lost or restored from an
		// older backup, and its revocation may have gone with it.
		if err != nil || revoked || (issuedByVidi && !known) {
			return nil, false
		}
	}
	return claims, true
}

// isDeviceToken reports whether verified claims belong to a device token rather than a person.
func (c ssoConfig) isDeviceToken(claims *jwt.RegisteredClaims) bool {
	if strings.HasPrefix(claims.Subject, devicePrefix) {
		return true
	}
	if claims.ID != "" && c.machineToken != nil {
		known, _, err := c.machineToken(claims.ID)
		return err != nil || known
	}
	return false
}

// Accept a signed proxy assertion or a signed machine bearer token, never
// unsigned identity headers/cookies. Reject ambiguous credentials. viaProxy is
// true when the credential came in the sign-in proxy's header.
func requestJWT(r *http.Request) (raw string, viaProxy bool) {
	proxy, auth := r.Header.Values(proxyJWTHeader), r.Header.Values("Authorization")
	if len(proxy) > 1 || len(auth) > 1 || (len(proxy) != 0 && len(auth) != 0) {
		return "", false
	}
	if len(proxy) == 1 {
		return proxy[0], true
	}
	if len(auth) == 1 {
		parts := strings.Fields(auth[0])
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return parts[1], false
		}
	}
	return "", false
}

type interactiveKey struct{}

// isInteractive reports whether the request comes from a person signed in through
// the proxy on the canonical host, as opposed to a device token. Only such
// requests may create or revoke device tokens.
func isInteractive(r *http.Request) bool {
	v, _ := r.Context().Value(interactiveKey{}).(bool)
	return v
}

func safeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

// This wraps the entire app, outside the mux: assets, posters, SPA routes, APIs
// and preflights have no bypass.
func (c ssoConfig) wrap(next http.Handler) http.Handler {
	if !c.enabled {
		return c.open.wrap(next)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		// Match the actual Host exactly, never an untrusted forwarded host.
		if c.redirectHost != "" && r.Host == c.redirectHost {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				jsonErr(w, http.StatusMisdirectedRequest, "Use the canonical origin; request was not replayed")
				return
			}
			// Concatenation with a fixed origin keeps even // paths same-origin.
			target := c.publicURL + r.URL.EscapedPath()
			if r.URL.RawQuery != "" || r.URL.ForceQuery {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusPermanentRedirect)
			return
		}
		w.Header().Set("Cache-Control", "private, no-store")
		raw, viaProxy := requestJWT(r)
		claims, ok := c.verifyJWT(raw)
		if !ok {
			w.Header().Set("WWW-Authenticate", `Bearer realm="vidi"`)
			jsonErr(w, http.StatusUnauthorized, "Authentication required")
			return
		}
		// The direct device route has no proxy to strip headers, so the proxy header
		// alone proves nothing: also require the canonical host and a non-device token.
		interactive := viaProxy && "https://"+r.Host == c.publicURL && !c.isDeviceToken(claims)
		r = r.WithContext(context.WithValue(r.Context(), interactiveKey{}, interactive))
		// No Origin is valid for authenticated machine calls. Any supplied
		// Origin on a mutation must be exactly the configured public origin.
		if !safeMethod(r.Method) {
			origins := r.Header.Values("Origin")
			if len(origins) != 0 && (len(origins) != 1 || origins[0] != c.publicURL) {
				jsonErr(w, http.StatusForbidden, "Offsite mutation forbidden")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
