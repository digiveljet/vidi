package main

import "database/sql"

func initDB() {
	db.Exec(`CREATE TABLE IF NOT EXISTS items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		imdb_id TEXT UNIQUE, title TEXT NOT NULL, year TEXT, type TEXT,
		genre TEXT, director TEXT, actors TEXT, plot TEXT, poster TEXT,
		runtime TEXT, language TEXT, country TEXT,
		imdb_rating TEXT, imdb_votes TEXT, rt_score TEXT, metascore TEXT,
		status TEXT DEFAULT 'want_to_watch',
		personal_rating INTEGER, rewatch INTEGER DEFAULT 0,
		watched_with TEXT, streaming TEXT, total_seasons TEXT,
		current_season INTEGER DEFAULT 1, current_episode INTEGER DEFAULT 0,
		notes TEXT, date_added TEXT,
		date_watched TEXT, providers_fi TEXT
	)`)
	db.Exec(`ALTER TABLE items ADD COLUMN slug TEXT`)
	db.Exec(`ALTER TABLE items ADD COLUMN poster_sm TEXT`)
	db.Exec(`ALTER TABLE items ADD COLUMN watch_next INTEGER DEFAULT 0`)
	db.Exec(`ALTER TABLE items ADD COLUMN trailer_key TEXT`)
	db.Exec(`ALTER TABLE items ADD COLUMN release_date TEXT`)
	db.Exec(`ALTER TABLE items ADD COLUMN tmdb_id INTEGER`)
	// MDBList ratings: RT audience "85%", Letterboxd "4.2" (of 5), Trakt "87%".
	db.Exec(`ALTER TABLE items ADD COLUMN rt_audience TEXT`)
	db.Exec(`ALTER TABLE items ADD COLUMN letterboxd TEXT`)
	db.Exec(`ALTER TABLE items ADD COLUMN trakt TEXT`)
	db.Exec(`ALTER TABLE items ADD COLUMN mdblist_checked TEXT`)
	// JustWatch per-service links (Finland), JSON: see watchLinksCache.
	db.Exec(`ALTER TABLE items ADD COLUMN watch_links TEXT`)
	// Status is binary: watched or not. Fold the retired states into "not watched".
	db.Exec(`UPDATE items SET status='want_to_watch' WHERE status IS NULL OR status NOT IN ('watched','want_to_watch')`)
	syncAllSeriesStatus()
	db.Exec(`CREATE TABLE IF NOT EXISTS notifications (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		item_id INTEGER,
		type TEXT,
		message TEXT,
		read INTEGER DEFAULT 0,
		created_at TEXT DEFAULT (datetime('now'))
	)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_notif_read ON notifications(read)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_notif_created ON notifications(created_at)`)
	db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_slug   ON items(slug)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_status ON items(status)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_type   ON items(type)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_title  ON items(title)`)

	// Episode tracking
	db.Exec(`CREATE TABLE IF NOT EXISTS episodes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		item_id INTEGER NOT NULL,
		season INTEGER NOT NULL,
		episode INTEGER NOT NULL,
		title TEXT,
		air_date TEXT,
		overview TEXT,
		runtime INTEGER,
		still_path TEXT,
		watched INTEGER DEFAULT 0,
		date_watched TEXT,
		UNIQUE(item_id, season, episode),
		FOREIGN KEY(item_id) REFERENCES items(id) ON DELETE CASCADE
	)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_ep_item ON episodes(item_id)`)
}

func rowToMap(rows *sql.Rows) ([]map[string]any, error) {
	cols, _ := rows.Columns()
	var result []map[string]any
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		rows.Scan(ptrs...)
		m := map[string]any{}
		for i, c := range cols {
			m[c] = vals[i]
		}
		result = append(result, m)
	}
	return result, rows.Err()
}
