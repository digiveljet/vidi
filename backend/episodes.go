package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func handleEpisodes(w http.ResponseWriter, r *http.Request) {
	// Routes:
	// GET  /api/episodes/{item_id}/seasons         → list seasons from TMDB
	// GET  /api/episodes/{item_id}                 → list all episodes with watch status
	// POST /api/episodes/{item_id}/fetch/{season}  → fetch & store season episodes from TMDB
	// PATCH /api/episodes/{item_id}/{season}/{episode} → toggle watched
	// PATCH /api/episodes/{item_id}/season/{season}    → mark entire season watched/unwatched

	path := strings.TrimPrefix(r.URL.Path, "/api/episodes/")
	parts := strings.Split(path, "/")
	if len(parts) < 1 {
		jsonErr(w, 400, "need item_id")
		return
	}
	itemID := parts[0]

	if r.Method == "GET" && len(parts) == 2 && parts[1] == "seasons" {
		// List seasons from TMDB
		episodeGetSeasons(w, itemID)
		return
	}
	if r.Method == "GET" && len(parts) == 1 {
		// List all stored episodes
		episodeList(w, itemID)
		return
	}
	if r.Method == "POST" && len(parts) == 3 && parts[1] == "fetch" {
		// Fetch season from TMDB
		episodeFetchSeason(w, itemID, parts[2])
		return
	}
	if r.Method == "PATCH" && len(parts) == 3 && parts[1] == "season" {
		// Toggle entire season
		episodeToggleSeason(w, r, itemID, parts[2])
		return
	}
	if r.Method == "PATCH" && len(parts) == 3 {
		// Toggle single episode
		episodeToggle(w, r, itemID, parts[1], parts[2])
		return
	}
	jsonErr(w, 404, "unknown episode route")
}

func episodeGetSeasons(w http.ResponseWriter, itemID string) {
	var imdbID, typ sql.NullString
	row := db.QueryRow("SELECT imdb_id, type FROM items WHERE id=?", itemID)
	if err := row.Scan(&imdbID, &typ); err != nil {
		jsonErr(w, 404, "item not found")
		return
	}
	if typ.String != "series" {
		jsonErr(w, 400, "not a series")
		return
	}

	tmdbID, _ := findTMDB(imdbID.String, typ.String)
	if tmdbID == 0 {
		jsonErr(w, 404, "TMDB not found")
		return
	}

	var detail map[string]any
	tmdbGet(fmt.Sprintf("/3/tv/%d?language=en-US", tmdbID), &detail)

	seasons := []map[string]any{}
	if ss, ok := detail["seasons"].([]any); ok {
		for _, s := range ss {
			sm, _ := s.(map[string]any)
			number, ok := sm["season_number"].(float64)
			if !ok || number == 0 {
				continue
			} // skip specials
			episodeCount, _ := sm["episode_count"].(float64)
			seasons = append(seasons, map[string]any{
				"season_number": int(number),
				"name":          sm["name"],
				"episode_count": int(episodeCount),
				"air_date":      sm["air_date"],
			})
		}
	}

	// Add watch progress from DB
	for i, s := range seasons {
		sn := s["season_number"].(int)
		var total, watched int
		db.QueryRow("SELECT COUNT(*), COALESCE(SUM(watched),0) FROM episodes WHERE item_id=? AND season=?", itemID, sn).Scan(&total, &watched)
		seasons[i]["episodes_stored"] = total
		seasons[i]["episodes_watched"] = watched
	}

	jsonResp(w, seasons)
}

func episodeFetchSeason(w http.ResponseWriter, itemID, seasonStr string) {
	season, err := strconv.Atoi(seasonStr)
	if err != nil || season < 0 || season > 1000 {
		jsonErr(w, 400, "season must be a number")
		return
	}
	var imdbID, typ sql.NullString
	row := db.QueryRow("SELECT imdb_id, type FROM items WHERE id=?", itemID)
	if err := row.Scan(&imdbID, &typ); err != nil {
		jsonErr(w, 404, "item not found")
		return
	}

	tmdbID, _ := findTMDB(imdbID.String, typ.String)
	if tmdbID == 0 {
		jsonErr(w, 404, "TMDB not found")
		return
	}

	var result map[string]any
	if err := tmdbGet(fmt.Sprintf("/3/tv/%d/season/%d?language=en-US", tmdbID, season), &result); err != nil {
		log.Printf("[episodes] season %d of item %s: %v", season, itemID, err)
		jsonErr(w, 502, "Could not load the season from TMDB")
		return
	}

	episodes, ok := result["episodes"].([]any)
	if !ok {
		jsonErr(w, 500, "no episodes")
		return
	}

	count := 0
	for _, e := range episodes {
		em, _ := e.(map[string]any)
		number, ok := em["episode_number"].(float64)
		if !ok {
			continue
		}
		epNum := int(number)
		title := ""
		if t, ok := em["name"].(string); ok {
			title = t
		}
		airDate := ""
		if a, ok := em["air_date"].(string); ok {
			airDate = a
		}
		overview := ""
		if o, ok := em["overview"].(string); ok {
			overview = o
		}
		runtime := 0
		if r, ok := em["runtime"].(float64); ok {
			runtime = int(r)
		}
		still := ""
		if s, ok := em["still_path"].(string); ok && s != "" {
			still = "https://image.tmdb.org/t/p/w300" + s
		}

		_, err := db.Exec(`INSERT OR IGNORE INTO episodes (item_id, season, episode, title, air_date, overview, runtime, still_path)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, itemID, season, epNum, title, airDate, overview, runtime, still)
		if err == nil {
			count++
		}
	}

	// Newly aired episodes arrive unseen, so a finished series becomes unfinished.
	syncSeriesStatus(itemID)
	jsonResp(w, map[string]any{"fetched": count, "total": len(episodes)})
}

func episodeList(w http.ResponseWriter, itemID string) {
	rows, err := db.Query("SELECT id, season, episode, title, air_date, overview, runtime, still_path, watched, date_watched FROM episodes WHERE item_id=? ORDER BY season, episode", itemID)
	if err != nil {
		log.Printf("[episodes] list item %s: %v", itemID, err)
		jsonErr(w, 500, "Could not load episodes")
		return
	}
	defer rows.Close()

	eps := []map[string]any{}
	for rows.Next() {
		var id, season, episode, runtime, watched int
		var title, airDate, overview, stillPath, dateWatched sql.NullString
		rows.Scan(&id, &season, &episode, &title, &airDate, &overview, &runtime, &stillPath, &watched, &dateWatched)
		eps = append(eps, map[string]any{
			"id": id, "season": season, "episode": episode,
			"title": title.String, "air_date": airDate.String,
			"overview": overview.String, "runtime": runtime,
			"still_path": stillPath.String, "watched": watched > 0,
			"date_watched": dateWatched.String,
		})
	}
	jsonResp(w, eps)
}

func episodeToggle(w http.ResponseWriter, r *http.Request, itemID, seasonStr, episodeStr string) {
	var body struct {
		Watched *bool `json:"watched"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}

	if body.Watched != nil {
		watched := 0
		dateWatched := ""
		if *body.Watched {
			watched = 1
			dateWatched = time.Now().In(helsinki).Format("2006-01-02")
		}
		db.Exec("UPDATE episodes SET watched=?, date_watched=? WHERE item_id=? AND season=? AND episode=?",
			watched, dateWatched, itemID, seasonStr, episodeStr)
		syncSeriesStatus(itemID)
	}
	jsonResp(w, map[string]string{"ok": "true"})
}

func episodeToggleSeason(w http.ResponseWriter, r *http.Request, itemID, seasonStr string) {
	var body struct {
		Watched bool `json:"watched"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}

	watched := 0
	dateWatched := ""
	if body.Watched {
		watched = 1
		dateWatched = time.Now().In(helsinki).Format("2006-01-02")
	}
	db.Exec("UPDATE episodes SET watched=?, date_watched=? WHERE item_id=? AND season=?",
		watched, dateWatched, itemID, seasonStr)
	syncSeriesStatus(itemID)
	jsonResp(w, map[string]string{"ok": "true"})
}
