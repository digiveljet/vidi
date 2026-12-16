package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAppVersionUsesStampedVersion(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = "2026.12.3"
	if got := appVersion(); got != "2026.12.3" {
		t.Fatalf("appVersion() = %q, want the stamped version", got)
	}

	version = "dev"
	if got := appVersion(); got != "dev" && !strings.HasPrefix(got, "dev+") {
		t.Fatalf("unstamped appVersion() = %q, want dev or dev+<commit>", got)
	}
}

func TestHandleVersion(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })
	version = "2026.1.12"

	w := httptest.NewRecorder()
	handleVersion(w, httptest.NewRequest(http.MethodGet, "/api/version", nil))
	var body map[string]string
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil || w.Code != 200 || body["version"] != "2026.1.12" {
		t.Fatalf("GET /api/version = %d %v (%v)", w.Code, body, err)
	}

	w = httptest.NewRecorder()
	handleVersion(w, httptest.NewRequest(http.MethodPost, "/api/version", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/version = %d, want 405", w.Code)
	}
}
