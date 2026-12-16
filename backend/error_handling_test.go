package main

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerErrorHidesDetails(t *testing.T) {
	w := httptest.NewRecorder()
	serverError(w, httptest.NewRequest("GET", "/api/items/1", nil), errors.New("no such table: items_secret_detail"))
	if w.Code != 500 || strings.Contains(w.Body.String(), "items_secret_detail") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

// TMDB answers are not ours to trust: odd shapes must be skipped, not crash.
func TestProcessProvidersToleratesUnexpectedShapes(t *testing.T) {
	raw := map[string]any{
		"FI": map[string]any{
			"flatrate": []any{"not an object", nil, 42.0, map[string]any{"provider_id": 8.0, "provider_name": "Netflix"}},
			"rent":     []any{[]any{"nested"}},
		},
		"US": map[string]any{"flatrate": []any{"x"}, "rent": []any{true}},
	}
	got := processProviders(raw, "FI", "tt-shape")
	found := false
	for _, p := range got.Providers {
		found = found || p["name"] == "Netflix"
	}
	if !found {
		t.Fatalf("real provider lost: %#v", got.Providers)
	}
}
