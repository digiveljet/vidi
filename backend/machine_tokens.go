package main

// Device tokens let clients such as the Apple TV app reach Vidi through a route
// that skips the sign-in proxy. Vidi signs them with the same HS256 secret,
// issuer and audience it already verifies, records each by its token ID (jti)
// so it can be revoked, and only creates or revokes them for a person signed in
// through the proxy, never for another device token.

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
)

const deviceTokenLifetime = 365 * 24 * time.Hour

func initMachineTokens() {
	db.Exec(`CREATE TABLE IF NOT EXISTS machine_tokens (
		jti TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		created_at TEXT NOT NULL,
		expires_at TEXT NOT NULL,
		revoked_at TEXT
	)`)
}

// lookupMachineToken is the ssoConfig.machineToken hook backed by the database.
func lookupMachineToken(jti string) (known, revoked bool, err error) {
	var revokedAt sql.NullString
	err = db.QueryRow("SELECT revoked_at FROM machine_tokens WHERE jti=?", jti).Scan(&revokedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, nil // Not a Vidi device token (e.g. a proxy assertion with its own jti).
	}
	if err != nil {
		return false, false, err
	}
	return true, revokedAt.Valid, nil
}

type deviceToken struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
}

// handleMachineTokens serves /api/machine-tokens:
//
//	GET    /api/machine-tokens       → whether sign-in is on, whether this session may manage tokens, active tokens
//	POST   /api/machine-tokens       → {"name"} creates a token and returns it once
//	DELETE /api/machine-tokens/{id}  → revokes a token
func handleMachineTokens(c ssoConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/machine-tokens"), "/")
		switch {
		case r.Method == http.MethodGet && id == "":
			listDeviceTokens(w, r, c)
		case r.Method == http.MethodPost && id == "":
			if !canManageDeviceTokens(w, r, c) {
				return
			}
			createDeviceToken(w, r, c)
		case r.Method == http.MethodDelete && id != "":
			if !canManageDeviceTokens(w, r, c) {
				return
			}
			revokeDeviceToken(w, id)
		default:
			jsonErr(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func canManageDeviceTokens(w http.ResponseWriter, r *http.Request, c ssoConfig) bool {
	if !c.enabled {
		jsonErr(w, http.StatusConflict, "Sign-in is off on this Vidi, so devices connect without a token.")
		return false
	}
	if !isInteractive(r) {
		jsonErr(w, http.StatusForbidden, "Device tokens can only be managed from a signed-in browser.")
		return false
	}
	return true
}

func listDeviceTokens(w http.ResponseWriter, r *http.Request, c ssoConfig) {
	tokens := []deviceToken{}
	if c.enabled {
		rows, err := db.Query(`SELECT jti, name, created_at, expires_at FROM machine_tokens
			WHERE revoked_at IS NULL AND expires_at > ? ORDER BY created_at DESC`, time.Now().UTC().Format(time.RFC3339))
		if err != nil {
			jsonErr(w, http.StatusInternalServerError, "Could not load device tokens")
			return
		}
		defer rows.Close()
		for rows.Next() {
			var t deviceToken
			if err := rows.Scan(&t.ID, &t.Name, &t.CreatedAt, &t.ExpiresAt); err != nil {
				jsonErr(w, http.StatusInternalServerError, "Could not read device tokens")
				return
			}
			tokens = append(tokens, t)
		}
	}
	jsonResp(w, map[string]any{
		"sign_in_required": c.enabled,
		"can_manage":       c.enabled && isInteractive(r),
		"tokens":           tokens,
	})
}

// cleanDeviceName keeps a short, printable label such as "Living room Apple TV".
func cleanDeviceName(raw string) string {
	name := strings.Join(strings.FieldsFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	if runes := []rune(name); len(runes) > 60 {
		name = strings.TrimSpace(string(runes[:60]))
	}
	if name == "" {
		name = "Apple TV"
	}
	return name
}

func createDeviceToken(w http.ResponseWriter, r *http.Request, c ssoConfig) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		jsonErr(w, http.StatusBadRequest, "Send JSON like {\"name\": \"Living room Apple TV\"}")
		return
	}
	name := cleanDeviceName(body.Name)

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		jsonErr(w, http.StatusInternalServerError, "Could not create a token")
		return
	}
	jti := hex.EncodeToString(idBytes)
	now := time.Now().UTC().Truncate(time.Second)
	expires := now.Add(deviceTokenLifetime)

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    c.issuer,
		Audience:  jwt.ClaimStrings{c.audience},
		Subject:   devicePrefix + jti,
		ID:        jti,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	}).SignedString(c.secret)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "Could not create a token")
		return
	}
	// Record before returning, so every token handed out can be revoked.
	if _, err := db.Exec("INSERT INTO machine_tokens (jti, name, created_at, expires_at) VALUES (?,?,?,?)",
		jti, name, now.Format(time.RFC3339), expires.Format(time.RFC3339)); err != nil {
		jsonErr(w, http.StatusInternalServerError, "Could not save the token")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	jsonResp(w, map[string]any{
		"token":  token,
		"device": deviceToken{ID: jti, Name: name, CreatedAt: now.Format(time.RFC3339), ExpiresAt: expires.Format(time.RFC3339)},
	})
}

func revokeDeviceToken(w http.ResponseWriter, id string) {
	res, err := db.Exec("UPDATE machine_tokens SET revoked_at=? WHERE jti=? AND revoked_at IS NULL",
		time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "Could not revoke the token")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		jsonErr(w, http.StatusNotFound, "No active token with that ID")
		return
	}
	jsonResp(w, map[string]bool{"ok": true})
}
