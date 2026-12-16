package main

import (
	"net/http/httptest"
	"testing"
)

// Each of these is refused before any TMDB request is made.
func TestTMDBPreviewRejectsUnexpectedPaths(t *testing.T) {
	for _, path := range []string{
		"/api/tmdb-preview/account/1",
		"/api/tmdb-preview/movie/abc",
		"/api/tmdb-preview/movie/0",
		"/api/tmdb-preview/movie/-5",
		"/api/tmdb-preview/tv/1%3Fsession_id=x",
		"/api/tmdb-preview/movie/1/videos",
		"/api/tmdb-preview/movie",
	} {
		w := httptest.NewRecorder()
		handleTMDBPreview(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 400 {
			t.Errorf("%s: got %d want 400", path, w.Code)
		}
	}
}

func TestEpisodeFetchRejectsNonNumericSeasons(t *testing.T) {
	for _, season := range []string{"x", "1?append_to_response=x", "-1", "1001", ""} {
		w := httptest.NewRecorder()
		episodeFetchSeason(w, "1", season)
		if w.Code != 400 {
			t.Errorf("season %q: got %d want 400", season, w.Code)
		}
	}
}

func TestDiscoverPage(t *testing.T) {
	for raw, want := range map[string]string{"": "1", "3": "3", "0": "1", "-2": "1", "501": "500", "2&region=US": "1", "abc": "1"} {
		r := httptest.NewRequest("GET", "/api/discover/trending", nil)
		q := r.URL.Query()
		q.Set("page", raw)
		r.URL.RawQuery = q.Encode()
		if got := discoverPage(r); got != want {
			t.Errorf("page %q: got %q want %q", raw, got, want)
		}
	}
}

func TestValidYouTubeKey(t *testing.T) {
	for _, ok := range []string{"M7lc1UVf-VE", "dQw4w9WgXcQ", "abc_DEF-12"} {
		if !validYouTubeKey(ok) {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"", "abc", "x?autoplay=1", "../../x", "key with space", "a\"onload=\"x", "%2F%2Fevil"} {
		if validYouTubeKey(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}
