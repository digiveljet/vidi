package main

import (
	"log"
	"net/http"
	"time"
)

// Titles missing an IMDb or Rotten Tomatoes rating. These are usually new or
// unreleased titles; the nightly refresh re-checks them daily, and Settings →
// Developer can re-check them on demand.

type missingRatingTitle struct {
	ID      int64    `json:"id"`
	Title   string   `json:"title"`
	Year    string   `json:"year,omitempty"`
	Slug    string   `json:"slug,omitempty"`
	Missing []string `json:"missing"`
}

type missingRatingItem struct {
	missingRatingTitle
	imdb, typ string
}

type missingRatingResult struct {
	Missing    int                  `json:"missing"`
	Updated    int                  `json:"updated"`
	Failed     int                  `json:"failed"`
	Unresolved []missingRatingTitle `json:"unresolved"`
}

func ratingMissing(v string) bool { return v == "" || v == "N/A" }

func titlesWithoutRatings() ([]missingRatingItem, error) {
	rows, err := db.Query(`SELECT id, COALESCE(imdb_id,''), COALESCE(type,''), COALESCE(title,''), COALESCE(year,''), COALESCE(slug,''),
		COALESCE(imdb_rating,''), COALESCE(rt_score,'') FROM items
		WHERE COALESCE(imdb_rating,'') IN ('', 'N/A') OR COALESCE(rt_score,'') IN ('', 'N/A')
		ORDER BY title COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []missingRatingItem{}
	for rows.Next() {
		var it missingRatingItem
		var imdbRating, rt string
		if err := rows.Scan(&it.ID, &it.imdb, &it.typ, &it.Title, &it.Year, &it.Slug, &imdbRating, &rt); err != nil {
			return nil, err
		}
		it.Missing = []string{}
		if ratingMissing(imdbRating) {
			it.Missing = append(it.Missing, "IMDb")
		}
		if ratingMissing(rt) {
			it.Missing = append(it.Missing, "RT")
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// fetchMissingRatings re-checks MDBList only for titles missing IMDb or RT.
// Updated counts titles that gained at least one of the two.
func fetchMissingRatings(fetch func(imdbID, itemType string) (mdblistRatings, error)) (missingRatingResult, error) {
	result := missingRatingResult{Unresolved: []missingRatingTitle{}}
	items, err := titlesWithoutRatings()
	if err != nil {
		return result, err
	}
	result.Missing = len(items)
	for i, it := range items {
		if it.imdb == "" {
			result.Unresolved = append(result.Unresolved, it.missingRatingTitle)
			continue
		}
		if i > 0 {
			time.Sleep(mdblistRequestGap)
		}
		r, err := fetch(it.imdb, it.typ)
		if err != nil {
			result.Failed++
			log.Printf("[ratings] %s: %v", it.Title, err)
			result.Unresolved = append(result.Unresolved, it.missingRatingTitle)
			continue
		}
		storeMDBListRatings(it.ID, r)
		var imdbRating, rt string
		db.QueryRow("SELECT COALESCE(imdb_rating,''), COALESCE(rt_score,'') FROM items WHERE id=?", it.ID).Scan(&imdbRating, &rt)
		still := missingRatingTitle{ID: it.ID, Title: it.Title, Year: it.Year, Slug: it.Slug, Missing: []string{}}
		if ratingMissing(imdbRating) {
			still.Missing = append(still.Missing, "IMDb")
		}
		if ratingMissing(rt) {
			still.Missing = append(still.Missing, "RT")
		}
		if len(still.Missing) < len(it.Missing) {
			result.Updated++
			log.Printf("[ratings] filled missing ratings id=%d title=%q", it.ID, it.Title)
		}
		if len(still.Missing) > 0 {
			result.Unresolved = append(result.Unresolved, still)
		}
	}
	log.Printf("[ratings] missing=%d updated=%d unresolved=%d failed=%d", result.Missing, result.Updated, len(result.Unresolved), result.Failed)
	return result, nil
}

// GET lists titles missing IMDb or RT; POST re-checks MDBList for each of them.
func handleMissingRatings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := titlesWithoutRatings()
		if err != nil {
			jsonErr(w, 500, "Could not list titles")
			return
		}
		titles := make([]missingRatingTitle, len(items))
		for i, it := range items {
			titles[i] = it.missingRatingTitle
		}
		jsonResp(w, map[string]any{"missing": len(titles), "titles": titles, "enabled": mdblistKey != ""})
	case http.MethodPost:
		if mdblistKey == "" {
			jsonErr(w, 503, "MDBList is not configured.")
			return
		}
		if !refreshMu.TryLock() {
			jsonErr(w, 409, "A metadata refresh is already running. Try again in a minute.")
			return
		}
		defer refreshMu.Unlock()
		result, err := fetchMissingRatings(fetchMDBListRatings)
		if err != nil {
			log.Printf("[ratings] missing fetch error: %v", err)
			jsonErr(w, 500, "Could not fetch ratings")
			return
		}
		jsonResp(w, result)
	default:
		jsonErr(w, 405, "GET or POST required")
	}
}
