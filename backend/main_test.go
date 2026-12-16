package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProviderCacheJSONIncludesVersionAndFreshness(t *testing.T) {
	raw := map[string]any{"FI": map[string]any{"link": "https://example.test"}}
	encoded := providerCacheJSON(raw)
	if encoded == "" {
		t.Fatal("providerCacheJSON returned an empty value")
	}

	var cache map[string]any
	if err := json.Unmarshal([]byte(encoded), &cache); err != nil {
		t.Fatalf("providerCacheJSON returned invalid JSON: %v", err)
	}
	if cache["v"] != float64(3) {
		t.Fatalf("cache version = %v, want 3", cache["v"])
	}
	if _, ok := cache["raw"].(map[string]any); !ok {
		t.Fatalf("cache raw payload missing: %#v", cache["raw"])
	}
	updatedAt, ok := cache["updated_at"].(string)
	if !ok || updatedAt == "" {
		t.Fatal("cache updated_at timestamp missing")
	}
	if _, err := time.Parse(time.RFC3339, updatedAt); err != nil {
		t.Fatalf("cache updated_at is not RFC3339: %v", err)
	}
}

func TestProcessProvidersIncludesFreeOffers(t *testing.T) {
	raw := map[string]any{
		"FI": map[string]any{
			"free": []any{map[string]any{
				"provider_id": float64(539), "provider_name": "Viddla", "logo_path": "/viddla.png",
			}},
		},
	}

	got := processProviders(raw, "FI", "tt-example")
	if len(got.Providers) != 1 || got.Providers[0]["name"] != "Viddla" {
		t.Fatalf("free offer missing from providers: %#v", got.Providers)
	}
}

func TestProcessProvidersAppliesNarrowStaleOfferExclusions(t *testing.T) {
	raw := map[string]any{
		"FI": map[string]any{
			"rent": []any{
				map[string]any{"provider_id": float64(423), "provider_name": "Blockbuster", "logo_path": "/blockbuster.png"},
				map[string]any{"provider_id": float64(553), "provider_name": "Telia Play", "logo_path": "/telia.png"},
				map[string]any{"provider_id": float64(2), "provider_name": "Apple TV Store", "logo_path": "/apple.png"},
			},
		},
	}

	corrected := processProviders(raw, "FI", "tt0457430")
	if len(corrected.Rent) != 1 || corrected.Rent[0]["name"] != "Apple TV Store" {
		t.Fatalf("stale Pan's Labyrinth offers were not narrowly removed: %#v", corrected.Rent)
	}

	unrelated := processProviders(raw, "FI", "tt-unrelated")
	if len(unrelated.Rent) != 3 {
		t.Fatalf("exclusion leaked to unrelated title: %#v", unrelated.Rent)
	}
}

func TestListItemsRejectsNonCountryStreamCountry(t *testing.T) {
	// Rejected before any query runs, so no database is needed.
	for _, country := range []string{"fi", "FIN", "F", "FI')--", "US.flatrate') IS NOT NULL OR 1=1 OR ('"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/items?streaming=1", nil)
		q := req.URL.Query()
		q.Set("stream_country", country)
		req.URL.RawQuery = q.Encode()
		listItems(rec, req)
		if rec.Code != 400 {
			t.Fatalf("stream_country %q: status = %d, want 400", country, rec.Code)
		}
	}
}

func TestValidCountryCode(t *testing.T) {
	for _, ok := range []string{"FI", "US", "GB"} {
		if !validCountryCode(ok) {
			t.Fatalf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "F", "fi", "FIN", "F1", "Ä"} {
		if validCountryCode(bad) {
			t.Fatalf("%q should be invalid", bad)
		}
	}
}
