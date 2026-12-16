package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"
)

func nightlyRefreshLoop() {
	for {
		now := time.Now().In(helsinki)
		// Schedule next run at 03:00 Helsinki time
		next := time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, helsinki)
		if now.After(next) {
			next = next.Add(24 * time.Hour)
		}
		log.Printf("[nightly] next refresh at %s", next.Format("2006-01-02 15:04"))
		time.Sleep(time.Until(next))
		runNightlyRefresh()
	}
}

func runNightlyRefresh() bool {
	if !refreshMu.TryLock() {
		log.Printf("[nightly] refresh skipped: another refresh is already running")
		return false
	}
	defer refreshMu.Unlock()
	log.Printf("[nightly] starting metadata refresh")

	// 1. Repair missing AND unreachable artwork using the same resolver as the button.
	if _, err := auditPosters(posterHealthy, resolvePoster); err != nil {
		log.Printf("[nightly] poster audit failed: %v", err)
	}

	// 2. Fill missing trailer keys
	// trailer_key=NULL → never checked; trailer_key='' → checked, no trailer found; trailer_key='xyz' → has trailer
	// Re-check items with NULL (never fetched) and items with '' that were added >30 days ago (trailer might be out now)
	rows, err := db.Query(`SELECT id, imdb_id, type, title, date_added FROM items WHERE imdb_id IS NOT NULL AND imdb_id != '' AND (trailer_key IS NULL OR (trailer_key='' AND date_added < date('now','-30 days')))`)
	if err == nil {
		var needsTrailer []struct {
			id               int64
			imdb, typ, title string
		}
		for rows.Next() {
			var id int64
			var imdb, typ, title, dateAdded sql.NullString
			rows.Scan(&id, &imdb, &typ, &title, &dateAdded)
			needsTrailer = append(needsTrailer, struct {
				id               int64
				imdb, typ, title string
			}{id, imdb.String, typ.String, title.String})
		}
		rows.Close()
		log.Printf("[nightly] %d items need trailer check", len(needsTrailer))
		found := 0
		for i, item := range needsTrailer {
			key := fetchTrailerKey(item.imdb, item.typ)
			db.Exec("UPDATE items SET trailer_key=? WHERE id=?", key, item.id) // store '' if no trailer
			if key != "" {
				found++
				addNotification(item.id, "trailer", "🎬 Trailer added: "+item.title)
				log.Printf("[nightly] trailer found: %s (%s)", item.title, key)
			}
			if i > 0 && i%5 == 0 {
				time.Sleep(300 * time.Millisecond)
			}
		}
		log.Printf("[nightly] trailers: %d/%d found", found, len(needsTrailer))
	}

	// 3. Ratings from MDBList (RT critic + audience, Letterboxd, Trakt): new titles
	// first, then anything not checked in a week. OMDb no longer returns RT.
	refreshMDBListRatings(mdblistNightlyCap, true)

	// 4. Per-service watch links from JustWatch (weekly per title).
	refreshWatchLinks(justWatchNightlyCap)

	updated, failed := refreshAllProviderCaches()
	log.Printf("[nightly] availability: %d updated, %d failed", updated, failed)

	log.Printf("[nightly] metadata refresh complete")
	return true
}

func handleRefreshAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		jsonErr(w, 405, "POST only")
		return
	}
	if !refreshMu.TryLock() {
		jsonErr(w, http.StatusConflict, "metadata refresh already running")
		return
	}
	defer refreshMu.Unlock()
	updated, failed := refreshAllProviderCaches()
	jsonResp(w, map[string]any{"ok": failed == 0, "updated": updated, "failed": failed})
}

func handleMetadataRefreshAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		jsonErr(w, 405, "POST only")
		return
	}
	if !runNightlyRefresh() {
		jsonErr(w, http.StatusConflict, "metadata refresh already running")
		return
	}
	jsonResp(w, map[string]any{"ok": true})
}
