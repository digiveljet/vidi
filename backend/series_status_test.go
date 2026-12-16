package main

import (
	"testing"
	"time"
)

func seedSeries(t *testing.T, status string, seen ...bool) int64 {
	t.Helper()
	if helsinki == nil {
		helsinki = time.UTC
	}
	initDB()
	res, err := db.Exec(`INSERT INTO items (imdb_id, title, type, status) VALUES ('tt-test', 'Show', 'series', ?)`, status)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	for i, s := range seen {
		w := 0
		if s {
			w = 1
		}
		db.Exec(`INSERT INTO episodes (item_id, season, episode, watched) VALUES (?, 1, ?, ?)`, id, i+1, w)
	}
	return id
}

func statusOf(id int64) (s string) {
	db.QueryRow("SELECT status FROM items WHERE id=?", id).Scan(&s)
	return
}

func TestSeriesIsWatchedOnlyWhenEveryEpisodeIsSeen(t *testing.T) {
	useTestDB(t)
	id := seedSeries(t, "watched", true, false)
	syncSeriesStatus(id)
	if got := statusOf(id); got != "want_to_watch" {
		t.Fatalf("one unseen episode: status = %q, want want_to_watch", got)
	}
	db.Exec("UPDATE episodes SET watched=1 WHERE item_id=?", id)
	syncSeriesStatus(id)
	if got := statusOf(id); got != "watched" {
		t.Fatalf("all seen: status = %q, want watched", got)
	}
	db.Exec(`INSERT INTO episodes (item_id, season, episode, watched) VALUES (?, 2, 1, 0)`, id)
	syncSeriesStatus(id)
	if got := statusOf(id); got != "want_to_watch" {
		t.Fatalf("new unseen episode: status = %q, want want_to_watch", got)
	}
}

func TestSeriesStatusChangeAppliesToEpisodes(t *testing.T) {
	useTestDB(t)
	id := seedSeries(t, "want_to_watch", true, false, false)
	applySeriesStatusToEpisodes(id, "watched")
	syncSeriesStatus(id)
	if _, total, seen := seriesEpisodeCounts(id); seen != total || statusOf(id) != "watched" {
		t.Fatalf("mark watched: %d/%d seen, status %q", seen, total, statusOf(id))
	}
	applySeriesStatusToEpisodes(id, "want_to_watch")
	syncSeriesStatus(id)
	if _, _, seen := seriesEpisodeCounts(id); seen != 0 || statusOf(id) != "want_to_watch" {
		t.Fatalf("mark not watched: %d seen, status %q", seen, statusOf(id))
	}
}

func TestSeriesWithoutEpisodesKeepsManualStatus(t *testing.T) {
	useTestDB(t)
	id := seedSeries(t, "watched")
	syncSeriesStatus(id)
	if got := statusOf(id); got != "watched" {
		t.Fatalf("no episodes: status = %q, want watched", got)
	}
}
