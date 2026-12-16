package main

import (
	"database/sql"
	"net/http"
)

func addNotification(itemID int64, notifType, message string) {
	db.Exec(`INSERT INTO notifications (item_id, type, message) VALUES (?,?,?)`, itemID, notifType, message)
}

func handleNotifications(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		rows, err := db.Query(`
			SELECT n.id, n.item_id, n.type, n.message, n.read, n.created_at,
			       i.title, i.poster_sm, i.slug
			FROM notifications n
			LEFT JOIN items i ON i.id = n.item_id
			ORDER BY n.created_at DESC LIMIT 50`)
		if err != nil {
			serverError(w, r, err)
			return
		}
		defer rows.Close()
		var out []map[string]any
		for rows.Next() {
			var id, itemID int64
			var notifType, message, createdAt sql.NullString
			var read int
			var title, posterSm, slug sql.NullString
			rows.Scan(&id, &itemID, &notifType, &message, &read, &createdAt, &title, &posterSm, &slug)
			out = append(out, map[string]any{
				"id": id, "item_id": itemID, "type": notifType.String,
				"message": message.String, "read": read == 1,
				"created_at": createdAt.String,
				"title":      title.String, "poster_sm": posterSm.String, "slug": slug.String,
			})
		}
		if out == nil {
			out = []map[string]any{}
		}
		jsonResp(w, out)
	case "PATCH":
		// mark all read
		db.Exec(`UPDATE notifications SET read=1 WHERE read=0`)
		jsonResp(w, map[string]any{"ok": true})
	default:
		jsonErr(w, 405, "method not allowed")
	}
}

func handleNotificationsUnread(w http.ResponseWriter, r *http.Request) {
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE read=0`).Scan(&count)
	jsonResp(w, map[string]any{"count": count})
}
