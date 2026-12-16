package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const justWatchMatrixJSON = `{"data":{"popularTitles":{"edges":[
 {"node":{"objectType":"MOVIE","content":{"originalReleaseYear":2003,"externalIds":{"imdbId":"tt0234215"}},"offers":[
   {"standardWebURL":"https://www.netflix.com/title/1","ios":"","tvos":"","package":{"packageId":8,"clearName":"Netflix"}}]}},
 {"node":{"objectType":"MOVIE","content":{"originalReleaseYear":1999,"externalIds":{"imdbId":"tt0133093"}},"offers":[
   {"standardWebURL":"https://www.netflix.com/title/80131731","ios":"https://www.netflix.com/watch/80131731","tvos":"nflx://www.netflix.com/watch/80131731?source=topshelf","package":{"packageId":8,"clearName":"Netflix"}},
   {"standardWebURL":"https://app.primevideo.com/detail?gti=a","ios":"https://app.primevideo.com/watch?gti=a","tvos":"aiv://aiv/watch?gti=a","package":{"packageId":10,"clearName":"Amazon Video"}},
   {"standardWebURL":"https://app.primevideo.com/detail?gti=BUY","ios":"","tvos":"","package":{"packageId":10,"clearName":"Amazon Video"}},
   {"standardWebURL":"https://elisaviihde.fi/elokuvat/6123/the-matrix","ios":"intent://x#Intent;end","tvos":null,"package":{"packageId":540,"clearName":"Elisa Viihde"}},
   {"standardWebURL":"javascript:alert(1)","ios":"http://insecure.example","tvos":"","package":{"packageId":99,"clearName":"Bad"}}]}}]}}}`

func TestParseJustWatchLinksMatchesIMDbAndSanitizes(t *testing.T) {
	links, found, err := parseJustWatchLinks([]byte(justWatchMatrixJSON), justWatchTitle{imdbID: "tt0133093"})
	if err != nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	if got := links["8"]; got.Web != "https://www.netflix.com/title/80131731" || got.TVOS != "nflx://www.netflix.com/watch/80131731?source=topshelf" || got.IOS == "" {
		t.Fatalf("netflix = %+v", got)
	}
	if links["10"].Web != "https://app.primevideo.com/detail?gti=a" {
		t.Fatalf("first offer per service must win: %+v", links["10"])
	}
	if l := links["540"]; l.Web == "" || l.IOS != "" || l.TVOS != "" {
		t.Fatalf("intent: and null links must be dropped: %+v", l)
	}
	if _, ok := links["99"]; ok {
		t.Fatal("a service with only unsafe links must be dropped")
	}

	if _, found, _ := parseJustWatchLinks([]byte(justWatchMatrixJSON), justWatchTitle{imdbID: "tt9999999"}); found {
		t.Fatal("a search result with another IMDb id must not match")
	}
	if _, _, err := parseJustWatchLinks([]byte(`{"errors":[{"message":"boom"}]}`), justWatchTitle{imdbID: "tt1"}); err == nil {
		t.Fatal("GraphQL errors must be returned")
	}
}

func TestSafeAppURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://tv.apple.com/fi/movie/x": "https://tv.apple.com/fi/movie/x",
		"nflx://www.netflix.com/watch/1":  "nflx://www.netflix.com/watch/1",
		"viaplay://viaplay.fi/leffat/x":   "viaplay://viaplay.fi/leffat/x",
		"http://example.com":              "",
		"javascript://alert(1)":           "",
		"JavaScript://alert(1)":           "",
		"vbscript://x":                    "",
		"blob://x":                        "",
		"intent://x#Intent;end":           "",
		"no-scheme":                       "",
		"bad scheme://x":                  "",
		"1nflx://x":                       "",
		"https://":                        "",
	} {
		if got := safeAppURL(in); got != want {
			t.Errorf("safeAppURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSafeWebURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.netflix.com/title/1":  "https://www.netflix.com/title/1",
		" https://viaplay.fi/x ":           "https://viaplay.fi/x",
		"nflx://www.netflix.com/watch/1":   "",
		"http://example.com":               "",
		"javascript:alert(1)":              "",
		"//evil.example/x":                 "",
		"/relative":                        "",
		"https://user:pass@evil.example/x": "",
	} {
		if got := safeWebURL(in); got != want {
			t.Errorf("safeWebURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAttachWatchLinksRechecksCachedLinks(t *testing.T) {
	providers := []map[string]string{{"id": "8", "name": "Netflix"}}
	attachWatchLinks(providers, map[string]watchLink{"8": {Web: "nflx://www.netflix.com/title/1", IOS: "javascript://x", TVOS: "nflx://www.netflix.com/watch/1"}})
	if providers[0]["web"] != "" || providers[0]["ios"] != "" || providers[0]["tvos"] != "nflx://www.netflix.com/watch/1" {
		t.Fatalf("%#v", providers[0])
	}
}

func TestProvidersEndpointAttachesWatchLinks(t *testing.T) {
	setupMDBListTest(t)
	raw := map[string]any{"FI": map[string]any{
		"flatrate": []any{map[string]any{"provider_id": 8.0, "provider_name": "Netflix", "logo_path": "/n.png"}},
		"rent": []any{
			map[string]any{"provider_id": 10.0, "provider_name": "Amazon Video", "logo_path": "/a.png"},
			map[string]any{"provider_id": 3000.0, "provider_name": "Elisa Viihde", "logo_path": "/e.png"},
			map[string]any{"provider_id": 35.0, "provider_name": "Rakuten TV", "logo_path": "/r.png"},
		},
	}}
	links, _, _ := parseJustWatchLinks([]byte(justWatchMatrixJSON), justWatchTitle{imdbID: "tt0133093"})
	b, _ := json.Marshal(watchLinksCache{V: 1, Country: "FI", Checked: "2026-12-05 20:00:00", Links: links})
	db.Exec(`INSERT INTO items (id, imdb_id, title, providers_fi, watch_links) VALUES (1, 'tt0133093', 'The Matrix', ?, ?)`, providerCacheJSON(raw), string(b))

	w := httptest.NewRecorder()
	handleProviders(w, httptest.NewRequest("GET", "/api/items/1/providers?country=FI", nil), "1")
	var got ProvidersResult
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Providers[0]["tvos"] != "nflx://www.netflix.com/watch/80131731?source=topshelf" || got.Providers[0]["id"] != "8" {
		t.Fatalf("netflix = %v", got.Providers[0])
	}
	if got.Rent[0]["web"] != "https://app.primevideo.com/detail?gti=a" {
		t.Fatalf("amazon = %v", got.Rent[0])
	}
	if got.Rent[1]["web"] != "https://elisaviihde.fi/elokuvat/6123/the-matrix" {
		t.Fatalf("name fallback (different id) failed: %v", got.Rent[1])
	}
	if _, ok := got.Rent[2]["web"]; ok {
		t.Fatalf("a service JustWatch has no link for must stay link-free: %v", got.Rent[2])
	}

	w = httptest.NewRecorder()
	handleProviders(w, httptest.NewRequest("GET", "/api/items/1/providers?country=US", nil), "1")
	if strings.Contains(w.Body.String(), "netflix.com") {
		t.Fatal("Finnish links must not be attached to other countries")
	}
}

func TestRefreshWatchLinks(t *testing.T) {
	setupMDBListTest(t)
	var searches []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Variables struct {
				F struct {
					SearchQuery string `json:"searchQuery"`
				} `json:"f"`
			} `json:"variables"`
		}
		json.Unmarshal(body, &req)
		searches = append(searches, req.Variables.F.SearchQuery)
		if req.Variables.F.SearchQuery == "Broken" {
			w.WriteHeader(500)
			fmt.Fprint(w, `{}`)
			return
		}
		fmt.Fprint(w, justWatchMatrixJSON)
	}))
	defer srv.Close()
	previous := justWatchURL
	justWatchURL = srv.URL
	t.Cleanup(func() { justWatchURL = previous })

	db.Exec(`INSERT INTO items (id, imdb_id, title) VALUES (1, 'tt0133093', 'The Matrix'), (2, 'tt0000002', 'Not on JustWatch'), (3, 'tt3', 'Broken'), (4, '', 'No IMDb')`)
	checked, matched, failed := refreshWatchLinks(10)
	if checked != 2 || matched != 1 || failed != 1 || len(searches) != 3 {
		t.Fatalf("checked=%d matched=%d failed=%d searches=%v", checked, matched, failed, searches)
	}
	var raw sql.NullString
	db.QueryRow(`SELECT watch_links FROM items WHERE id=2`).Scan(&raw)
	if c := loadWatchLinks(raw); c == nil || len(c) != 0 {
		t.Fatalf("an unmatched title must be stored as checked with no links: %v", raw)
	}
	db.QueryRow(`SELECT watch_links FROM items WHERE id=3`).Scan(&raw)
	if raw.Valid {
		t.Fatal("a failed lookup must not be stored, so it is retried")
	}
	searches = nil
	if c, _, _ := refreshWatchLinks(10); c != 0 || len(searches) != 1 {
		t.Fatalf("second run must only retry the failure: checked=%d searches=%v", c, searches)
	}
}

func TestParseJustWatchLinksFallsBackToTitleAndYear(t *testing.T) {
	body := []byte(`{"data":{"popularTitles":{"edges":[
 {"node":{"objectType":"MOVIE","content":{"title":"The Tunnel","originalReleaseYear":2013,"externalIds":{"imdbId":"tt2711738"}},"offers":[
   {"standardWebURL":"https://example.com/2013","package":{"packageId":2,"clearName":"Apple TV Store"}}]}},
 {"node":{"objectType":"MOVIE","content":{"title":"The Tunnel","originalReleaseYear":2019,"externalIds":{"imdbId":null}},"offers":[
   {"standardWebURL":"https://tv.apple.com/fi/movie/the-tunnel/umc.1","tvos":"https://tv.apple.com/fi/movie/the-tunnel/umc.1","package":{"packageId":2,"clearName":"Apple TV Store"}}]}}]}}}`)

	links, found, err := parseJustWatchLinks(body, justWatchTitle{title: "The Tunnel", imdbID: "tt8323668", year: "2019"})
	if err != nil || !found || links["2"].TVOS != "https://tv.apple.com/fi/movie/the-tunnel/umc.1" {
		t.Fatalf("an IMDb-less result with the same title and year must match: found=%v err=%v links=%+v", found, err, links)
	}
	if _, found, _ := parseJustWatchLinks(body, justWatchTitle{title: "The Tunnel", imdbID: "tt8323668", year: "2018"}); found {
		t.Fatal("another year must not match")
	}
	if _, found, _ := parseJustWatchLinks(body, justWatchTitle{title: "Tunnel", imdbID: "tt8323668", year: "2019"}); found {
		t.Fatal("another title must not match")
	}
	links, _, _ = parseJustWatchLinks(body, justWatchTitle{title: "The Tunnel", imdbID: "tt2711738", year: "2019"})
	if links["2"].Web != "https://example.com/2013" {
		t.Fatalf("an IMDb match must win over a title match: %+v", links)
	}
}
