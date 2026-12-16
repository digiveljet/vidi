package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// A title has no image when its poster field is empty or "N/A", or points at an
// uploaded file that is gone. This is decided locally, without any network checks.
func posterMissing(poster string) bool {
	if poster == "" || poster == "N/A" {
		return true
	}
	if strings.HasPrefix(poster, "/posters/") {
		name := strings.TrimPrefix(strings.SplitN(poster, "?", 2)[0], "/posters/")
		if name != filepath.Base(name) {
			return true
		}
		info, err := os.Stat(filepath.Join("posters", name))
		return err != nil || info.IsDir() || info.Size() == 0
	}
	return false
}

type missingPosterTitle struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Year  string `json:"year,omitempty"`
	Slug  string `json:"slug,omitempty"`
}

type missingPosterResult struct {
	Missing    int                  `json:"missing"`
	Updated    int                  `json:"updated"`
	Unresolved []missingPosterTitle `json:"unresolved"`
}

type missingPosterItem struct {
	missingPosterTitle
	imdb, typ, poster, small string
}

func titlesWithoutPoster() ([]missingPosterItem, error) {
	rows, err := db.Query("SELECT id,COALESCE(imdb_id,''),COALESCE(type,''),COALESCE(title,''),COALESCE(year,''),COALESCE(slug,''),COALESCE(poster,''),COALESCE(poster_sm,'') FROM items ORDER BY title COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []missingPosterItem{}
	for rows.Next() {
		var it missingPosterItem
		if err := rows.Scan(&it.ID, &it.imdb, &it.typ, &it.Title, &it.Year, &it.Slug, &it.poster, &it.small); err != nil {
			return nil, err
		}
		if posterMissing(it.poster) {
			items = append(items, it)
		}
	}
	return items, rows.Err()
}

// fetchMissingPosters looks up artwork only for titles that have none.
// Titles that already have a poster are never touched or checked over the network.
func fetchMissingPosters(resolve func(string, string) (string, string)) (missingPosterResult, error) {
	result := missingPosterResult{Unresolved: []missingPosterTitle{}}
	items, err := titlesWithoutPoster()
	if err != nil {
		return result, err
	}
	result.Missing = len(items)
	for _, it := range items {
		poster, small := "", ""
		if it.imdb != "" {
			poster, small = resolve(it.imdb, it.typ)
		}
		if poster == "" {
			result.Unresolved = append(result.Unresolved, it.missingPosterTitle)
			continue
		}
		if small == "" {
			small = poster
		}
		// Skip if the poster changed (e.g. an upload) while we were looking.
		res, err := db.Exec("UPDATE items SET poster=?,poster_sm=? WHERE id=? AND COALESCE(poster,'')=? AND COALESCE(poster_sm,'')=?", poster, small, it.ID, it.poster, it.small)
		if err != nil {
			return result, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			result.Updated++
			log.Printf("[posters] fetched missing poster id=%d title=%q", it.ID, it.Title)
		}
	}
	log.Printf("[posters] missing=%d updated=%d unresolved=%d", result.Missing, result.Updated, len(result.Unresolved))
	return result, nil
}

// GET lists titles without a poster; POST tries to fetch one for each of them.
func handleMissingPosters(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := titlesWithoutPoster()
		if err != nil {
			jsonErr(w, 500, "Could not list titles")
			return
		}
		titles := make([]missingPosterTitle, len(items))
		for i, it := range items {
			titles[i] = it.missingPosterTitle
		}
		jsonResp(w, map[string]any{"missing": len(titles), "titles": titles})
	case http.MethodPost:
		if !refreshMu.TryLock() {
			jsonErr(w, 409, "A metadata refresh is already running. Try again in a minute.")
			return
		}
		defer refreshMu.Unlock()
		result, err := fetchMissingPosters(resolvePoster)
		if err != nil {
			log.Printf("[posters] missing fetch error: %v", err)
			jsonErr(w, 500, "Could not fetch posters")
			return
		}
		jsonResp(w, result)
	default:
		jsonErr(w, 405, "GET or POST required")
	}
}
