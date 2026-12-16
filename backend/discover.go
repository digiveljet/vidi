package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type DiscoverItem struct {
	GenreIDs   []int   `json:"genre_ids,omitempty"` // internal, stripped before response
	TmdbID     int64   `json:"tmdb_id"`
	MediaType  string  `json:"media_type"`
	Title      string  `json:"title"`
	Year       string  `json:"year"`
	Poster     string  `json:"poster"`
	Rating     float64 `json:"rating"`
	Overview   string  `json:"overview"`
	HasTrailer bool    `json:"has_trailer"`
}

// trailerCache caches has-trailer results to avoid repeated TMDB calls
var trailerCache sync.Map // key: "movie-123" or "tv-123"

func fetchHasTrailers(items []DiscoverItem) []DiscoverItem {
	var wg sync.WaitGroup
	for i := range items {
		key := items[i].MediaType + "-" + fmt.Sprintf("%d", items[i].TmdbID)
		if v, ok := trailerCache.Load(key); ok {
			items[i].HasTrailer, _ = v.(bool)
			continue
		}
		wg.Add(1)
		go func(idx int, cacheKey, mtype string, tmdbID int64) {
			defer wg.Done()
			var result map[string]any
			endpoint := "/3/movie/" + fmt.Sprintf("%d", tmdbID) + "/videos"
			if mtype == "tv" {
				endpoint = "/3/tv/" + fmt.Sprintf("%d", tmdbID) + "/videos"
			}
			has := false
			if tmdbGet(endpoint, &result) == nil {
				if vids, ok := result["results"].([]any); ok {
					for _, v := range vids {
						vm, _ := v.(map[string]any)
						if vm == nil {
							continue
						}
						if str(vm["type"]) == "Trailer" && str(vm["site"]) == "YouTube" {
							has = true
							break
						}
					}
				}
			}
			trailerCache.Store(cacheKey, has)
			items[idx].HasTrailer = has
		}(i, key, items[i].MediaType, items[i].TmdbID)
	}
	wg.Wait()
	return items
}

func tmdbResultsToItems(results []any, defaultType string) []DiscoverItem {
	var items []DiscoverItem
	for _, r := range results {
		m, _ := r.(map[string]any)
		if m == nil {
			continue
		}
		id, _ := m["id"].(float64)
		mtype := defaultType
		if mt, ok := m["media_type"].(string); ok && mt != "" {
			mtype = mt
		}
		if mtype == "person" {
			continue
		}
		title := str(m["title"])
		if title == "" {
			title = str(m["name"])
		}
		date := str(m["release_date"])
		if date == "" {
			date = str(m["first_air_date"])
		}
		year := ""
		if len(date) >= 4 {
			year = date[:4]
		}
		poster := ""
		if p := str(m["poster_path"]); p != "" {
			poster = "https://image.tmdb.org/t/p/w500" + p
		}
		rating, _ := m["vote_average"].(float64)
		overview := str(m["overview"])
		items = append(items, DiscoverItem{TmdbID: int64(id), MediaType: mtype, Title: title, Year: year, Poster: poster, Rating: rating, Overview: overview})
	}
	return items
}

func tmdbResultsToItemsWithGenres(results []any, defaultType string) []DiscoverItem {
	items := tmdbResultsToItems(results, defaultType)
	for i, r := range results {
		m, _ := r.(map[string]any)
		if m == nil {
			continue
		}
		if gids, ok := m["genre_ids"].([]any); ok {
			for _, g := range gids {
				if gf, ok := g.(float64); ok {
					items[i].GenreIDs = append(items[i].GenreIDs, int(gf))
				}
			}
		}
	}
	return items
}

func filterByGenre(items []DiscoverItem, genreID string) []DiscoverItem {
	strip := func(items []DiscoverItem) []DiscoverItem {
		for i := range items {
			items[i].GenreIDs = nil
		}
		return items
	}
	if genreID == "" {
		return strip(items)
	}
	target := 0
	fmt.Sscanf(genreID, "%d", &target)
	var out []DiscoverItem
	for _, item := range items {
		for _, g := range item.GenreIDs {
			if g == target {
				out = append(out, item)
				break
			}
		}
	}
	return strip(out)
}

// discoverPage is the requested page as a number TMDB accepts (1 to 500).
func discoverPage(r *http.Request) string {
	p, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || p < 1 {
		p = 1
	}
	return strconv.Itoa(min(p, 500))
}

// genreParams returns TMDB genre ID strings for movies and TV given a genre name.
var movieGenreIDs = map[string]string{
	"action": "28", "adventure": "12", "animation": "16", "comedy": "35",
	"crime": "80", "documentary": "99", "drama": "18", "fantasy": "14",
	"horror": "27", "mystery": "9648", "romance": "10749", "sci-fi": "878",
	"thriller": "53", "western": "37", "family": "10751", "history": "36",
}
var tvGenreIDs = map[string]string{
	"action": "10759", "adventure": "10759", "animation": "16", "comedy": "35",
	"crime": "80", "documentary": "99", "drama": "18", "fantasy": "10765",
	"horror": "9648", "mystery": "9648", "romance": "10749", "sci-fi": "10765",
	"thriller": "80", "western": "37", "family": "10751", "history": "36",
}

func genreParams(r *http.Request) (movieGenre, tvGenre string) {
	g := strings.ToLower(r.URL.Query().Get("genre"))
	if g == "" || g == "all" {
		return "", ""
	}
	return movieGenreIDs[g], tvGenreIDs[g]
}

func withGenre(base, genreID string) string {
	if genreID == "" {
		return base
	}
	return base + "&with_genres=" + genreID
}

func handleDiscoverTrending(w http.ResponseWriter, r *http.Request) {
	page := discoverPage(r)
	movieG, tvG := genreParams(r)
	var all []DiscoverItem
	if movieG == "" && tvG == "" {
		// No genre filter — use native trending endpoint
		var result map[string]any
		if err := tmdbGet("/3/trending/all/week?language=en-US&page="+page, &result); err != nil {
			jsonErr(w, 502, "TMDB error")
			return
		}
		results, _ := result["results"].([]any)
		jsonResp(w, fetchHasTrailers(tmdbResultsToItems(results, "movie")))
		return
	}
	// Genre filtered — use discover with popularity sort
	var movies, shows map[string]any
	tmdbGet(withGenre("/3/discover/movie?sort_by=popularity.desc&language=en-US&page="+page, movieG), &movies)
	tmdbGet(withGenre("/3/discover/tv?sort_by=popularity.desc&language=en-US&page="+page, tvG), &shows)
	if r, _ := movies["results"].([]any); r != nil {
		all = append(all, tmdbResultsToItems(r, "movie")...)
	}
	if r, _ := shows["results"].([]any); r != nil {
		all = append(all, tmdbResultsToItems(r, "tv")...)
	}
	jsonResp(w, fetchHasTrailers(all))
}

func handleDiscoverStreamingFI(w http.ResponseWriter, r *http.Request) {
	page := discoverPage(r)
	movieG, tvG := genreParams(r)
	providers := "8|337|384|76|78|315|119|350"
	var movies, shows map[string]any
	tmdbGet(withGenre("/3/discover/movie?watch_region=FI&with_watch_providers="+providers+"&sort_by=primary_release_date.desc&language=en-US&page="+page, movieG), &movies)
	tmdbGet(withGenre("/3/discover/tv?watch_region=FI&with_watch_providers="+providers+"&sort_by=first_air_date.desc&language=en-US&page="+page, tvG), &shows)
	var all []DiscoverItem
	if r, _ := movies["results"].([]any); r != nil {
		all = append(all, tmdbResultsToItems(r, "movie")...)
	}
	if r, _ := shows["results"].([]any); r != nil {
		all = append(all, tmdbResultsToItems(r, "tv")...)
	}
	jsonResp(w, fetchHasTrailers(all))
}

func handleDiscoverUpcoming(w http.ResponseWriter, r *http.Request) {
	page := discoverPage(r)
	movieG, tvG := genreParams(r)
	var movies, shows map[string]any
	tmdbGet("/3/movie/upcoming?language=en-US&region=US&page="+page, &movies)
	tmdbGet("/3/tv/on_the_air?language=en-US&page="+page, &shows)
	var all []DiscoverItem
	if res, _ := movies["results"].([]any); res != nil {
		items := tmdbResultsToItemsWithGenres(res, "movie")
		all = append(all, filterByGenre(items, movieG)...)
	}
	if res, _ := shows["results"].([]any); res != nil {
		items := tmdbResultsToItemsWithGenres(res, "tv")
		all = append(all, filterByGenre(items, tvG)...)
	}
	jsonResp(w, fetchHasTrailers(all))
}

func handleDiscoverPicks(w http.ResponseWriter, r *http.Request) {
	// Get top genres from library
	rows, err := db.Query(`SELECT genre FROM items WHERE genre IS NOT NULL AND genre != 'N/A' AND status IN ('watched','want_to_watch') LIMIT 200`)
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer rows.Close()
	genreCount := map[string]int{}
	for rows.Next() {
		var g string
		rows.Scan(&g)
		for _, part := range strings.Split(g, ",") {
			genreCount[strings.TrimSpace(part)]++
		}
	}
	// TMDB genre IDs for top genres
	tmdbGenres := map[string]string{
		"Action": "28", "Adventure": "12", "Animation": "16", "Comedy": "35",
		"Crime": "80", "Documentary": "99", "Drama": "18", "Fantasy": "14",
		"Horror": "27", "Mystery": "9648", "Romance": "10749", "Science Fiction": "878",
		"Thriller": "53", "Western": "37", "Sci-Fi": "878",
	}
	genreIDs := []string{}
	type gs struct {
		name  string
		count int
	}
	sorted := []gs{}
	for k, v := range genreCount {
		sorted = append(sorted, gs{k, v})
	}
	for i := range sorted {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].count > sorted[i].count {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	for _, g := range sorted {
		if id, ok := tmdbGenres[g.name]; ok {
			genreIDs = append(genreIDs, id)
			if len(genreIDs) >= 3 {
				break
			}
		}
	}
	genreParam := strings.Join(genreIDs, "|")
	if genreParam == "" {
		genreParam = "18|28|878"
	} // fallback: drama, action, sci-fi
	var movies, shows map[string]any
	page := discoverPage(r)
	filterMovieG, filterTvG := genreParams(r)
	if filterMovieG != "" {
		genreParam = filterMovieG
	}
	if filterTvG != "" {
		genreParam = filterTvG
	}
	tmdbGet("/3/discover/movie?with_genres="+genreParam+"&sort_by=vote_average.desc&vote_count.gte=200&language=en-US&page="+page, &movies)
	tmdbGet("/3/discover/tv?with_genres="+genreParam+"&sort_by=vote_average.desc&vote_count.gte=50&language=en-US&page="+page, &shows)
	var all []DiscoverItem
	if r, _ := movies["results"].([]any); r != nil {
		all = append(all, tmdbResultsToItems(r, "movie")...)
	}
	if r, _ := shows["results"].([]any); r != nil {
		all = append(all, tmdbResultsToItems(r, "tv")...)
	}
	jsonResp(w, fetchHasTrailers(all))
}
