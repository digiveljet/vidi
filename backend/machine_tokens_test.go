package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// useTestDB points the package database at a throwaway file for one test.
func useTestDB(t *testing.T) {
	t.Helper()
	previous := db
	testDB, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "vidi-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	db = testDB
	initMachineTokens()
	t.Cleanup(func() { testDB.Close(); db = previous })
}

// tokenApp is the SSO-wrapped app with the token routes and a stand-in /api/items.
func tokenApp(c ssoConfig) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/machine-tokens", handleMachineTokens(c))
	mux.HandleFunc("/api/machine-tokens/", handleMachineTokens(c))
	mux.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	return c.wrap(mux)
}

func call(h http.Handler, method, target string, headers http.Header, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	for k, v := range headers {
		r.Header[k] = v
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func person(t *testing.T, c ssoConfig) http.Header {
	return http.Header{proxyJWTHeader: []string{signSSO(t, c, testClaims(c), jwt.SigningMethodHS256, c.secret)}}
}

func bearer(token string) http.Header {
	return http.Header{"Authorization": []string{"Bearer " + token}}
}

func createToken(t *testing.T, app http.Handler, c ssoConfig) (token, id string) {
	t.Helper()
	w := call(app, "POST", testPublicURL+"/api/machine-tokens", person(t, c), `{"name":"Living room Apple TV"}`)
	if w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	var out struct {
		Token  string      `json:"token"`
		Device deviceToken `json:"device"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Token, out.Device.ID
}

func TestDeviceTokenLifecycle(t *testing.T) {
	useTestDB(t)
	c := testSSO(t)
	c.machineToken = lookupMachineToken
	app := tokenApp(c)

	token, id := createToken(t, app, c)
	claims, ok := c.verifyJWT(token)
	if !ok || claims.Subject != devicePrefix+id || claims.ID != id {
		t.Fatalf("minted token does not verify as a device token: %+v", claims)
	}
	if d := time.Until(claims.ExpiresAt.Time); d < 364*24*time.Hour || d > 366*24*time.Hour {
		t.Fatalf("lifetime = %v, want about a year", d)
	}
	if w := call(app, "GET", "https://vidi-tv.example/api/items", bearer(token), ""); w.Code != 204 {
		t.Fatalf("device token rejected on the direct route: %d", w.Code)
	}

	w := call(app, "GET", testPublicURL+"/api/machine-tokens", person(t, c), "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Living room Apple TV") || !strings.Contains(w.Body.String(), `"can_manage":true`) {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), token) {
		t.Fatal("list must never return token values")
	}

	if w := call(app, "DELETE", testPublicURL+"/api/machine-tokens/"+id, person(t, c), ""); w.Code != 200 {
		t.Fatalf("revoke: %d %s", w.Code, w.Body)
	}
	if w := call(app, "GET", "https://vidi-tv.example/api/items", bearer(token), ""); w.Code != 401 {
		t.Fatalf("revoked token still accepted: %d", w.Code)
	}
	if w := call(app, "DELETE", testPublicURL+"/api/machine-tokens/"+id, person(t, c), ""); w.Code != 404 {
		t.Fatalf("second revoke: %d", w.Code)
	}
}

// Losing the token table (a reset, or a restore from an older backup) must not
// bring a revoked token back.
func TestDeviceTokenUnknownToVidiIsRejected(t *testing.T) {
	useTestDB(t)
	c := testSSO(t)
	c.machineToken = lookupMachineToken
	app := tokenApp(c)
	token, id := createToken(t, app, c)
	if w := call(app, "DELETE", testPublicURL+"/api/machine-tokens/"+id, person(t, c), ""); w.Code != 200 {
		t.Fatalf("revoke: %d", w.Code)
	}
	if _, err := db.Exec("DELETE FROM machine_tokens"); err != nil {
		t.Fatal(err)
	}
	if w := call(app, "GET", "https://vidi-tv.example/api/items", bearer(token), ""); w.Code != 401 {
		t.Fatalf("revoked token accepted once its record was gone: %d", w.Code)
	}

	// The same shape signed outside Vidi is not a token Vidi issued either.
	cl := testClaims(c)
	cl.ID = "0123456789abcdef0123456789abcdef"
	cl.Subject = devicePrefix + cl.ID
	if c.validJWT(signSSO(t, c, cl, jwt.SigningMethodHS256, c.secret)) {
		t.Fatal("device token with no record accepted")
	}
	c.machineToken = nil
	if c.validJWT(signSSO(t, c, cl, jwt.SigningMethodHS256, c.secret)) {
		t.Fatal("device token accepted with no way to check its record")
	}

	// Hand-made tokens from before Vidi issued them keep working until they expire.
	c.machineToken = lookupMachineToken
	for _, hand := range []jwt.RegisteredClaims{
		{Subject: devicePrefix + "living-room"},
		{Subject: devicePrefix + "living-room", ID: "other-id"},
		{Subject: "appletv"},
	} {
		cl := testClaims(c)
		cl.Subject, cl.ID = hand.Subject, hand.ID
		if !c.validJWT(signSSO(t, c, cl, jwt.SigningMethodHS256, c.secret)) {
			t.Errorf("hand-made token %q / %q rejected", hand.Subject, hand.ID)
		}
	}
}

// A device token must never mint or revoke tokens, however it is presented.
func TestDeviceTokensCannotManageTokens(t *testing.T) {
	useTestDB(t)
	c := testSSO(t)
	c.machineToken = lookupMachineToken
	app := tokenApp(c)
	token, id := createToken(t, app, c)

	asProxyHeader := http.Header{proxyJWTHeader: []string{token}}
	for _, tc := range []struct {
		name    string
		target  string
		headers http.Header
	}{
		{"bearer on direct host", "https://vidi-tv.example/api/machine-tokens", bearer(token)},
		{"bearer on canonical host", testPublicURL + "/api/machine-tokens", bearer(token)},
		{"proxy header on direct host", "https://vidi-tv.example/api/machine-tokens", asProxyHeader},
		{"proxy header on canonical host", testPublicURL + "/api/machine-tokens", asProxyHeader},
	} {
		if w := call(app, "POST", tc.target, tc.headers, `{}`); w.Code != 403 {
			t.Errorf("%s: create = %d, want 403", tc.name, w.Code)
		}
		if w := call(app, "DELETE", tc.target+"/"+id, tc.headers, ""); w.Code != 403 {
			t.Errorf("%s: revoke = %d, want 403", tc.name, w.Code)
		}
	}

	// A hand-made device token (device: subject, no recorded ID) is a device too.
	cl := testClaims(c)
	cl.Subject = devicePrefix + "hand-made"
	handMade := signSSO(t, c, cl, jwt.SigningMethodHS256, c.secret)
	if w := call(app, "POST", testPublicURL+"/api/machine-tokens", http.Header{proxyJWTHeader: []string{handMade}}, `{}`); w.Code != 403 {
		t.Errorf("device subject via proxy header: %d, want 403", w.Code)
	}
	// A person's proxy assertion on a non-canonical host is not interactive either.
	if w := call(app, "POST", "https://vidi-tv.example/api/machine-tokens", person(t, c), `{}`); w.Code != 403 {
		t.Errorf("person on direct host: %d, want 403", w.Code)
	}
	// Unauthenticated requests never reach the handler.
	if w := call(app, "POST", testPublicURL+"/api/machine-tokens", nil, `{}`); w.Code != 401 {
		t.Errorf("anonymous create: %d, want 401", w.Code)
	}
}

func TestDeviceTokensWithSignInOff(t *testing.T) {
	useTestDB(t)
	c, err := loadSSOConfig(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	app := tokenApp(c)
	const local = "http://localhost:8794"
	if w := call(app, "POST", local+"/api/machine-tokens", nil, `{}`); w.Code != 409 {
		t.Fatalf("create with sign-in off: %d, want 409", w.Code)
	}
	w := call(app, "GET", local+"/api/machine-tokens", nil, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"sign_in_required":false`) {
		t.Fatalf("list with sign-in off: %d %s", w.Code, w.Body)
	}
}

func TestMachineTokenLookupFailsClosed(t *testing.T) {
	c := testSSO(t)
	c.machineToken = func(string) (bool, bool, error) { return false, false, sql.ErrConnDone }
	cl := testClaims(c)
	cl.ID = "abc"
	if c.validJWT(signSSO(t, c, cl, jwt.SigningMethodHS256, c.secret)) {
		t.Fatal("a lookup error must reject the token")
	}
	cl.ID = ""
	if !c.validJWT(signSSO(t, c, cl, jwt.SigningMethodHS256, c.secret)) {
		t.Fatal("tokens without an ID don't need the lookup")
	}
}

func TestCleanDeviceName(t *testing.T) {
	for in, want := range map[string]string{
		"":                      "Apple TV",
		"  Living\troom\n TV  ": "Living room TV",
		"Bad\x00name":           "Bad name",
		strings.Repeat("a", 80): strings.Repeat("a", 60),
	} {
		if got := cleanDeviceName(in); got != want {
			t.Errorf("cleanDeviceName(%q) = %q, want %q", in, got, want)
		}
	}
}
