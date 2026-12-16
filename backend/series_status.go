package main

import "time"

// A series is watched only when every stored episode is seen. Series without
// stored episodes keep their manual status, since there is nothing to count.

// seriesEpisodeCounts returns (stored, seen) for an item, and whether it is a series.
func seriesEpisodeCounts(itemID any) (isSeries bool, total, seen int) {
	var typ string
	if err := db.QueryRow("SELECT COALESCE(type,'') FROM items WHERE id=?", itemID).Scan(&typ); err != nil || typ != "series" {
		return false, 0, 0
	}
	db.QueryRow("SELECT COUNT(*), COALESCE(SUM(watched > 0),0) FROM episodes WHERE item_id=?", itemID).Scan(&total, &seen)
	return true, total, seen
}

// syncSeriesStatus derives a series' status from its episodes after they change.
func syncSeriesStatus(itemID any) {
	isSeries, total, seen := seriesEpisodeCounts(itemID)
	if !isSeries || total == 0 {
		return
	}
	if seen == total {
		db.Exec(`UPDATE items SET status='watched', date_watched=COALESCE(NULLIF(date_watched,''), ?) WHERE id=? AND status!='watched'`,
			time.Now().In(helsinki).Format("2006-01-02 15:04:05"), itemID)
		return
	}
	db.Exec(`UPDATE items SET status='want_to_watch' WHERE id=? AND status='watched'`, itemID)
}

// applySeriesStatusToEpisodes makes an explicit status change on a series
// true for its episodes: Watched marks every episode seen, and Not watched
// clears them. Returns false when the item is not a series with episodes.
func applySeriesStatusToEpisodes(itemID any, status string) bool {
	isSeries, total, _ := seriesEpisodeCounts(itemID)
	if !isSeries || total == 0 {
		return false
	}
	if status == "watched" {
		db.Exec(`UPDATE episodes SET watched=1, date_watched=? WHERE item_id=? AND watched=0`,
			time.Now().In(helsinki).Format("2006-01-02"), itemID)
	} else {
		db.Exec(`UPDATE episodes SET watched=0, date_watched='' WHERE item_id=?`, itemID)
	}
	return true
}

// syncAllSeriesStatus applies the episode rule to every tracked series on startup.
func syncAllSeriesStatus() {
	rows, err := db.Query(`SELECT DISTINCT item_id FROM episodes`)
	if err != nil {
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		syncSeriesStatus(id)
	}
}
