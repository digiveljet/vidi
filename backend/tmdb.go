package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func tmdbGet(path string, out any) error {
	req, err := http.NewRequest("GET", "https://api.themoviedb.org"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tmdbToken)
	resp, err := tmdbClient.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		resp.Body.Close()
		time.Sleep(time.Second)
		if resp, err = tmdbClient.Do(req); err != nil {
			return err
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("TMDB returned %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func findTMDB(imdbID, mediaType string) (int64, string) {
	mtype := "movie"
	if mediaType == "series" {
		mtype = "tv"
	}
	var result map[string]any
	if err := tmdbGet("/3/find/"+url.PathEscape(imdbID)+"?external_source=imdb_id", &result); err != nil {
		return 0, mtype
	}
	key := "movie_results"
	if mtype == "tv" {
		key = "tv_results"
	}
	items, _ := result[key].([]any)
	if len(items) == 0 {
		// The stored IMDb ID can be wrong or hand-made (manual_*). Fall back to
		// an exact title + year search so availability, posters and trailers
		// still resolve instead of failing every night.
		return findTMDBByStoredTitle(imdbID, mtype), mtype
	}
	m, _ := items[0].(map[string]any)
	switch id := m["id"].(type) {
	case float64:
		return int64(id), mtype
	}
	return 0, mtype
}

var trailingYear = regexp.MustCompile(`\s*\((\d{4})\)\s*$`)

func normalizeTitle(s string) string {
	s = trailingYear.ReplaceAllString(s, "")
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

type tmdbCandidate struct {
	ID    int64
	Title string
	Date  string
}

// pickTMDBMatch returns a TMDB ID only when exactly one candidate has the same
// normalized title and a release year within one year. Ambiguity returns 0.
func pickTMDBMatch(title, year string, cands []tmdbCandidate) int64 {
	want := normalizeTitle(title)
	y, err := strconv.Atoi(strings.TrimSpace(year))
	if want == "" || err != nil {
		return 0
	}
	var match int64
	for _, c := range cands {
		if normalizeTitle(c.Title) != want || len(c.Date) < 4 {
			continue
		}
		cy, err := strconv.Atoi(c.Date[:4])
		if err != nil || cy < y-1 || cy > y+1 {
			continue
		}
		if match != 0 && match != c.ID {
			return 0
		}
		match = c.ID
	}
	return match
}

func findTMDBByStoredTitle(imdbID, mtype string) int64 {
	if db == nil || imdbID == "" {
		return 0
	}
	var title, year string
	if err := db.QueryRow("SELECT title, COALESCE(year,'') FROM items WHERE imdb_id=?", imdbID).Scan(&title, &year); err != nil {
		return 0
	}
	if m := trailingYear.FindStringSubmatch(title); m != nil && year == "" {
		year = m[1]
	}
	if len(year) > 4 {
		year = year[:4]
	}
	query := strings.TrimSpace(trailingYear.ReplaceAllString(title, ""))
	var result struct {
		Results []struct {
			ID           int64  `json:"id"`
			Title        string `json:"title"`
			Name         string `json:"name"`
			ReleaseDate  string `json:"release_date"`
			FirstAirDate string `json:"first_air_date"`
		} `json:"results"`
	}
	if err := tmdbGet("/3/search/"+mtype+"?query="+url.QueryEscape(query), &result); err != nil {
		return 0
	}
	cands := make([]tmdbCandidate, 0, len(result.Results))
	for _, r := range result.Results {
		cands = append(cands, tmdbCandidate{ID: r.ID, Title: r.Title + r.Name, Date: r.ReleaseDate + r.FirstAirDate})
	}
	return pickTMDBMatch(title, year, cands)
}
