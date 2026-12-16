package main

import (
	"database/sql"
	"log"
	"net/http"
)

// Discover lists come from TMDB, so matching them to the library needs each
// item's TMDB ID. It is resolved once (IMDb ID, then exact title+year) and stored.

func resolveItemTMDBID(id int64, imdbID, typ string) int64 {
	tmdbID, _ := findTMDB(imdbID, typ)
	if tmdbID != 0 {
		db.Exec("UPDATE items SET tmdb_id=? WHERE id=?", tmdbID, id)
	}
	return tmdbID
}

// backfillTMDBIDs resolves items that have no stored TMDB ID yet.
func backfillTMDBIDs() {
	if tmdbToken == "" {
		return
	}
	rows, err := db.Query(`SELECT id, COALESCE(imdb_id,''), COALESCE(type,'') FROM items WHERE tmdb_id IS NULL OR tmdb_id = 0`)
	if err != nil {
		return
	}
	type pending struct {
		id         int64
		imdb, kind string
	}
	var todo []pending
	for rows.Next() {
		var p pending
		if rows.Scan(&p.id, &p.imdb, &p.kind) == nil {
			todo = append(todo, p)
		}
	}
	rows.Close()
	if len(todo) == 0 {
		return
	}
	found := 0
	for _, p := range todo {
		if resolveItemTMDBID(p.id, p.imdb, p.kind) != 0 {
			found++
		}
	}
	log.Printf("[tmdb-ids] resolved %d/%d", found, len(todo))
}

func handleLibraryIDs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		jsonErr(w, 405, "GET required")
		return
	}
	rows, err := db.Query("SELECT COALESCE(imdb_id,''), tmdb_id, COALESCE(type,''), COALESCE(status,'') FROM items")
	if err != nil {
		jsonErr(w, 500, "Could not load library IDs")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var imdb, typ, status string
		var tmdb sql.NullInt64
		if err := rows.Scan(&imdb, &tmdb, &typ, &status); err != nil {
			jsonErr(w, 500, "Could not read library IDs")
			return
		}
		out = append(out, map[string]any{"imdb_id": imdb, "tmdb_id": tmdb.Int64, "type": typ, "status": status})
	}
	if rows.Err() != nil {
		jsonErr(w, 500, "Could not read library IDs")
		return
	}
	jsonResp(w, out)
}
