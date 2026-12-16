package main

import (
	"database/sql"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var posterHTTP = &http.Client{Timeout: 10 * time.Second}

func posterHealthy(poster string) bool {
	if poster == "" || poster == "N/A" {
		return false
	}
	if strings.HasPrefix(poster, "/posters/") {
		path := strings.SplitN(poster, "?", 2)[0]
		name := strings.TrimPrefix(path, "/posters/")
		if name != filepath.Base(name) {
			return false
		}
		info, err := os.Stat(filepath.Join("posters", name))
		return err == nil && !info.IsDir() && info.Size() > 0
	}
	u, err := url.Parse(poster)
	if err != nil || u.Scheme != "https" {
		return false
	}
	switch u.Hostname() {
	case "image.tmdb.org", "m.media-amazon.com", "images-na.ssl-images-amazon.com", "ia.media-imdb.com":
	default:
		return false
	}
	req, err := http.NewRequest("GET", poster, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "Vidi poster health check")
	res, err := posterHTTP.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(res.Body, head)
	return n > 0 && strings.HasPrefix(http.DetectContentType(head[:n]), "image/")
}

type posterAuditResult struct {
	Checked    int `json:"checked"`
	Updated    int `json:"updated"`
	Unresolved int `json:"unresolved"`
}
type posterAuditItem struct {
	id                              int64
	imdb, typ, title, poster, small string
}

// Called under refreshMu by nightly and manual refreshes. Only missing/broken
// images are repaired; healthy artwork (including custom uploads) is preserved.
func auditPosters(healthy func(string) bool, resolve func(string, string) (string, string)) (posterAuditResult, error) {
	result := posterAuditResult{}
	rows, err := db.Query("SELECT id,imdb_id,type,title,poster,poster_sm FROM items")
	if err != nil {
		return result, err
	}
	items := []posterAuditItem{}
	for rows.Next() {
		var item posterAuditItem
		var imdb, typ, poster, small sql.NullString
		if err := rows.Scan(&item.id, &imdb, &typ, &item.title, &poster, &small); err != nil {
			rows.Close()
			return result, err
		}
		item.imdb = imdb.String
		item.typ = typ.String
		item.poster = poster.String
		item.small = small.String
		items = append(items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	broken := make([]bool, len(items))
	jobs := make(chan int)
	var workers sync.WaitGroup
	for w := 0; w < 8; w++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := range jobs {
				item := items[i]
				broken[i] = !healthy(item.poster)
				if !broken[i] && item.small != "" && item.small != "N/A" && item.small != item.poster {
					broken[i] = !healthy(item.small)
				}
			}
		}()
	}
	for i := range items {
		jobs <- i
	}
	close(jobs)
	workers.Wait()
	result.Checked = len(items)
	for i, item := range items {
		if !broken[i] {
			continue
		}
		poster, small := "", ""
		if item.imdb != "" {
			poster, small = resolve(item.imdb, item.typ)
		}
		if poster == "" || small == "" || !healthy(poster) || (small != poster && !healthy(small)) {
			result.Unresolved++
			log.Printf("[posters] unresolved id=%d title=%q; current artwork kept", item.id, item.title)
			continue
		}
		// Do not overwrite a poster changed by the user while the audit was running.
		res, err := db.Exec("UPDATE items SET poster=?,poster_sm=? WHERE id=? AND COALESCE(poster,'')=? AND COALESCE(poster_sm,'')=?", poster, small, item.id, item.poster, item.small)
		if err != nil {
			return result, err
		}
		count, err := res.RowsAffected()
		if err != nil {
			return result, err
		}
		if count > 0 {
			result.Updated++
			log.Printf("[posters] repaired id=%d title=%q", item.id, item.title)
		}
	}
	log.Printf("[posters] checked=%d updated=%d unresolved=%d", result.Checked, result.Updated, result.Unresolved)
	return result, nil
}

func handlePosterAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonErr(w, 405, "POST required")
		return
	}
	if !refreshMu.TryLock() {
		jsonErr(w, 409, "Metadata refresh already running")
		return
	}
	defer refreshMu.Unlock()
	result, err := auditPosters(posterHealthy, resolvePoster)
	if err != nil {
		log.Printf("[posters] audit error: %v", err)
		jsonErr(w, 500, "Poster audit failed")
		return
	}
	jsonResp(w, result)
}
