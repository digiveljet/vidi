package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONBody(t *testing.T) {
	handler := limitRequestBodies(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if decodeJSONBody(w, r, &body) {
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	for _, tc := range []struct {
		name, method, path, body string
		want                     int
	}{
		{"object", "PATCH", "/api/items/1", `{"notes":"hi"}`, 204},
		{"empty body", "PATCH", "/api/items/1", ``, 204},
		{"not JSON", "PATCH", "/api/items/1", `notes=hi`, 400},
		{"wrong type", "PATCH", "/api/items/1", `["notes"]`, 400},
		{"over the cap", "PATCH", "/api/items/1", `{"notes":"` + strings.Repeat("a", maxJSONBody) + `"}`, 413},
		{"poster path keeps its own limit", "POST", "/api/items/1/poster", `{"notes":"` + strings.Repeat("a", maxJSONBody) + `"}`, 204},
		{"poster suffix on another method is capped", "PATCH", "/api/items/1/poster", `{"notes":"` + strings.Repeat("a", maxJSONBody) + `"}`, 413},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if w.Code != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, w.Code, tc.want)
		}
	}
}
