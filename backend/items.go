package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/draw"
)

func handleItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		listItems(w, r)
	case "POST":
		addItem(w, r)
	default:
		jsonErr(w, 405, "method not allowed")
	}
}

func listItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	ranges, err := parseLibraryRatingRanges(q)
	if err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	sql := "SELECT id,imdb_id,title,year,type,status,genre,director,actors,plot,poster,poster_sm,imdb_rating,imdb_votes,metascore,rt_score,rt_audience,letterboxd,trakt,runtime,language,country,personal_rating,notes,watched_with,rewatch,watch_next,streaming,date_watched,date_added,current_season,current_episode,total_seasons,slug,release_date,trailer_key FROM items WHERE 1=1"
	var args []any

	if s := q.Get("status"); s != "" {
		parts := splitCSV(s)
		if len(parts) == 1 {
			sql += " AND status=?"
			args = append(args, parts[0])
		} else if len(parts) > 1 {
			sql += " AND status IN (" + placeholders(len(parts)) + ")"
			for _, p := range parts {
				args = append(args, p)
			}
		}
	}
	if t := q.Get("type"); t != "" {
		parts := splitCSV(t)
		if len(parts) == 1 {
			sql += " AND type=?"
			args = append(args, parts[0])
		} else if len(parts) > 1 {
			sql += " AND type IN (" + placeholders(len(parts)) + ")"
			for _, p := range parts {
				args = append(args, p)
			}
		}
	}
	if search := q.Get("q"); search != "" {
		sql += " AND (title LIKE ? OR genre LIKE ? OR director LIKE ? OR actors LIKE ?)"
		for i := 0; i < 4; i++ {
			args = append(args, "%"+search+"%")
		}
	}
	streamCountry := q.Get("stream_country")
	if streamCountry == "" {
		streamCountry = "FI"
	}
	// The country is interpolated into a JSON path below, so it must never be
	// anything but a two-letter ISO 3166-1 code.
	if !validCountryCode(streamCountry) {
		jsonErr(w, 400, "stream_country must be a two-letter country code")
		return
	}
	if q.Get("streaming") == "1" {
		// Support both v=3 (raw.FI.flatrate) and old format ($.providers)
		sql += ` AND providers_fi IS NOT NULL AND (` +
			`json_extract(providers_fi,'$.raw.` + streamCountry + `.flatrate') IS NOT NULL ` +
			`OR (json_extract(providers_fi,'$.v') IS NULL AND json_extract(providers_fi,'$.providers') IS NOT NULL AND json_extract(providers_fi,'$.providers') != '[]')` +
			`)`
	}
	if q.Get("vpn") == "1" {
		// Support both v=3 (raw.XX) and old format ($.other)
		sql += ` AND providers_fi IS NOT NULL AND (` +
			`json_extract(providers_fi,'$.raw.US.flatrate') IS NOT NULL OR ` +
			`json_extract(providers_fi,'$.raw.US.rent') IS NOT NULL OR ` +
			`json_extract(providers_fi,'$.raw.GB.flatrate') IS NOT NULL OR ` +
			`json_extract(providers_fi,'$.raw.GB.rent') IS NOT NULL OR ` +
			`json_extract(providers_fi,'$.raw.SE.flatrate') IS NOT NULL OR ` +
			`json_extract(providers_fi,'$.raw.DE.flatrate') IS NOT NULL OR ` +
			`json_extract(providers_fi,'$.raw.CA.flatrate') IS NOT NULL OR ` +
			`(json_extract(providers_fi,'$.v') IS NULL AND json_extract(providers_fi,'$.other') IS NOT NULL AND json_extract(providers_fi,'$.other') != '[]')` +
			`)`
	}
	if q.Get("watch_next") == "1" {
		sql += ` AND watch_next = 1`
	}

	allowedSort := map[string]bool{"date_added": true, "title": true, "year": true, "imdb_rating": true, "personal_rating": true, "release_date": true}
	sort := q.Get("sort")
	if !allowedSort[sort] {
		sort = "date_added"
	}
	order := "DESC"
	if q.Get("order") == "asc" {
		order = "ASC"
	}
	if sort == "release_date" {
		sql += " ORDER BY CASE WHEN release_date > date('now') THEN 0 ELSE 1 END, release_date DESC"
	} else {
		sql += " ORDER BY " + sort + " " + order
	}

	rows, err := db.Query(sql, args...)
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer rows.Close()
	items, err := rowToMap(rows)
	if err != nil {
		jsonErr(w, 500, "Could not read library items")
		return
	}
	jsonResp(w, filterLibraryRatings(items, ranges))
}

func addItem(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ImdbID string `json:"imdb_id"`
		Title  string `json:"title"`
		Year   string `json:"year"`
	}
	if !decodeJSONBody(w, r, &body) {
		return
	}

	data, err := omdbGet(body.ImdbID, body.Title, body.Year)
	if err != nil || data["Response"] == "False" {
		jsonErr(w, 404, "not found")
		return
	}

	rt := extractRT(data)
	slug := slugify(str(data["Title"]), str(data["Year"]))
	_, err = db.Exec(`INSERT OR IGNORE INTO items
		(imdb_id,title,year,type,genre,director,actors,plot,poster,runtime,language,country,
		 imdb_rating,imdb_votes,rt_score,metascore,total_seasons,slug,date_added)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		str(data["imdbID"]), str(data["Title"]), str(data["Year"]),
		str(data["Type"]), str(data["Genre"]), str(data["Director"]),
		str(data["Actors"]), str(data["Plot"]), str(data["Poster"]),
		str(data["Runtime"]), str(data["Language"]), str(data["Country"]),
		str(data["imdbRating"]), str(data["imdbVotes"]), rt,
		str(data["Metascore"]), str(data["totalSeasons"]), slug, nowHel(),
	)
	if err != nil {
		serverError(w, r, err)
		return
	}

	row := db.QueryRow("SELECT id FROM items WHERE imdb_id=?", data["imdbID"])
	var id int64
	row.Scan(&id)

	// Fetch providers + release_date in background
	go func() {
		refreshItemMDBList(id, str(data["imdbID"]), str(data["Type"]))
		refreshItemWatchLinks(id, str(data["Title"]), str(data["imdbID"]), str(data["Year"]))
		resolveItemTMDBID(id, str(data["imdbID"]), str(data["Type"]))
		raw := fetchRawProviders(str(data["imdbID"]), str(data["Type"]))
		if raw != nil {
			db.Exec("UPDATE items SET providers_fi=? WHERE id=?", providerCacheJSON(raw), id)
		}

		// Get release_date from TMDB
		mtype := "movie"
		if str(data["Type"]) == "series" {
			mtype = "tv"
		}
		var result map[string]any
		tmdbGet("/3/find/"+url.PathEscape(str(data["imdbID"]))+"?external_source=imdb_id", &result)
		key := mtype + "_results"
		if items, ok := result[key].([]any); ok && len(items) > 0 {
			m, _ := items[0].(map[string]any)
			rd := str(m["release_date"])
			if rd == "" {
				rd = str(m["first_air_date"])
			}
			if rd != "" {
				db.Exec("UPDATE items SET release_date=? WHERE id=?", rd, id)
			}
		}
	}()

	jsonResp(w, map[string]any{"ok": true, "id": id, "title": data["Title"], "slug": slug})
}

func handleItem(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/items/")
	parts := strings.SplitN(path, "/", 2)
	id := parts[0]
	sub := ""
	if len(parts) > 1 {
		sub = parts[1]
	}

	switch {
	case sub == "providers":
		handleProviders(w, r, id)
	case sub == "trailer":
		handleTrailer(w, r, id)
	case sub == "similar":
		handleSimilar(w, r, id)
	case sub == "poster" && r.Method == "POST":
		handlePosterUpload(w, r, id)
	case r.Method == "GET" && sub == "":
		getItem(w, r, id)
	case r.Method == "PATCH" && sub == "":
		updateItem(w, r, id)
	case r.Method == "DELETE" && sub == "":
		deleteItem(w, r, id)
	default:
		jsonErr(w, 404, "not found")
	}
}

func getItem(w http.ResponseWriter, r *http.Request, id string) {
	row, err := db.Query("SELECT * FROM items WHERE id=?", id)
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer row.Close()
	items, _ := rowToMap(row)
	if len(items) == 0 {
		jsonErr(w, 404, "not found")
		return
	}
	jsonResp(w, items[0])
}

const (
	maxPosterBytes = 20 << 20
	// A decoded image costs memory by pixel count, not file size: a few
	// kilobytes of PNG can declare gigabytes of pixels. These bounds admit any
	// phone photo and are checked from the header, before decoding.
	maxPosterSide   = 8192
	maxPosterPixels = 50_000_000
)

// One poster is decoded and resized at a time, so uploads cannot multiply the
// memory a single image needs.
var posterUploadMu sync.Mutex

func handlePosterUpload(w http.ResponseWriter, r *http.Request, id string) {
	itemID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || itemID <= 0 {
		jsonErr(w, 404, "not found")
		return
	}
	var exists int
	if err := db.QueryRow("SELECT 1 FROM items WHERE id=?", itemID).Scan(&exists); err != nil {
		jsonErr(w, 404, "not found")
		return
	}

	// The slack covers the multipart framing around a file of exactly the limit.
	r.Body = http.MaxBytesReader(w, r.Body, maxPosterBytes+(1<<20))
	// Keep little in memory: an upload waiting its turn below rests on disk.
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			jsonErr(w, http.StatusRequestEntityTooLarge, "The image is larger than 20 MB.")
			return
		}
		jsonErr(w, 400, "missing poster field")
		return
	}
	file, _, err := r.FormFile("poster")
	if err != nil {
		jsonErr(w, 400, "missing poster field")
		return
	}
	defer file.Close()

	config, _, err := image.DecodeConfig(file)
	if err != nil {
		jsonErr(w, 400, "That file is not a JPEG or PNG image.")
		return
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxPosterSide || config.Height > maxPosterSide ||
		config.Width*config.Height > maxPosterPixels {
		jsonErr(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("The image is too large. Use one up to %d pixels on its longest side.", maxPosterSide))
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		jsonErr(w, 500, "Could not read the image")
		return
	}

	posterUploadMu.Lock()
	defer posterUploadMu.Unlock()
	img, _, err := image.Decode(file)
	if err != nil {
		jsonErr(w, 400, "That file is not a JPEG or PNG image.")
		return
	}

	name := fmt.Sprintf("item-%d", itemID)
	smURL := "/posters/" + name + "-sm.jpg"
	lgURL := "/posters/" + name + "-lg.jpg"

	// The small poster is made from the large one, which is already cheap to scale.
	large := resizeToWidth(img, 1200)
	for _, out := range []struct {
		img  image.Image
		file string
	}{{large, name + "-lg.jpg"}, {resizeToWidth(large, 800), name + "-sm.jpg"}} {
		if err := saveJPEG(out.img, filepath.Join("posters", out.file)); err != nil {
			log.Printf("[posters] upload for id=%d failed: %v", itemID, err)
			jsonErr(w, 500, "Could not save the poster")
			return
		}
	}

	db.Exec("UPDATE items SET poster=?, poster_sm=? WHERE id=?", lgURL, smURL, itemID)
	jsonResp(w, map[string]string{"ok": "true", "poster": lgURL, "poster_sm": smURL})
}

// resizeToWidth scales src down to maxWidth, preserving aspect ratio. Images
// already that narrow are returned as they are.
func resizeToWidth(src image.Image, maxWidth int) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= maxWidth {
		return src
	}
	newH := max(1, int(float64(h)*float64(maxWidth)/float64(w)))
	dst := image.NewRGBA(image.Rect(0, 0, maxWidth, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}

func saveJPEG(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 88}); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// register image formats
func init() {
	_ = png.Decode // ensure png is registered
}

func handleItemBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/api/items/by-slug/")
	slug = strings.Trim(slug, "/")
	row, err := db.Query("SELECT * FROM items WHERE slug=?", slug)
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer row.Close()
	items, _ := rowToMap(row)
	if len(items) == 0 {
		jsonErr(w, 404, "not found")
		return
	}
	jsonResp(w, items[0])
}

func updateItem(w http.ResponseWriter, r *http.Request, id string) {
	var body map[string]any
	if !decodeJSONBody(w, r, &body) {
		return
	}
	if len(body) == 0 {
		jsonResp(w, map[string]bool{"ok": true})
		return
	}

	// A title is either watched or not. Older clients may still send
	// watching/dropped; store those as not watched.
	if s, ok := body["status"]; ok {
		body["status"] = normalizeStatus(s)
	}

	// Only a real status change touches a series' episodes: the detail page
	// sends the whole form (status included) when saving a note or rating.
	var previousStatus string
	db.QueryRow("SELECT COALESCE(status,'') FROM items WHERE id=?", id).Scan(&previousStatus)

	// Auto set date_watched when marking watched
	if s, ok := body["status"]; ok && s == "watched" {
		if _, has := body["date_watched"]; !has {
			body["date_watched"] = time.Now().In(helsinki).Format("2006-01-02 15:04:05")
		}
	}

	allowed := map[string]bool{"status": true, "personal_rating": true, "rewatch": true, "watched_with": true,
		"streaming": true, "current_season": true, "current_episode": true, "notes": true, "date_watched": true, "watch_next": true}
	var sets []string
	var args []any
	for k, v := range body {
		if allowed[k] {
			sets = append(sets, k+"=?")
			args = append(args, v)
		}
	}
	if len(sets) == 0 {
		jsonResp(w, map[string]bool{"ok": true})
		return
	}
	args = append(args, id)
	db.Exec("UPDATE items SET "+strings.Join(sets, ",")+` WHERE id=?`, args...)
	if s, ok := body["status"].(string); ok && s != normalizeStatus(previousStatus) {
		applySeriesStatusToEpisodes(id, s)
	}
	syncSeriesStatus(id)
	jsonResp(w, map[string]bool{"ok": true})
}

func deleteItem(w http.ResponseWriter, r *http.Request, id string) {
	db.Exec("DELETE FROM items WHERE id=?", id)
	jsonResp(w, map[string]bool{"ok": true})
}

func handleProviders(w http.ResponseWriter, r *http.Request, id string) {
	country := r.URL.Query().Get("country")
	if country == "" {
		country = "FI"
	}

	row := db.QueryRow("SELECT imdb_id, type, providers_fi, watch_links FROM items WHERE id=?", id)
	var imdbID, typ, provJSON, linksJSON sql.NullString
	if err := row.Scan(&imdbID, &typ, &provJSON, &linksJSON); err != nil {
		jsonErr(w, 404, "not found")
		return
	}

	// Try raw cache (v=3: country-agnostic raw TMDB results)
	var rawResults map[string]any
	var updatedAt string
	if provJSON.Valid && provJSON.String != "" {
		var cached map[string]any
		if json.Unmarshal([]byte(provJSON.String), &cached) == nil {
			if v, _ := cached["v"].(float64); v >= 3 {
				rawResults, _ = cached["raw"].(map[string]any)
				updatedAt, _ = cached["updated_at"].(string)
			}
		}
	}

	// Cache miss — fetch from TMDB and store raw
	if rawResults == nil {
		rawResults = fetchRawProviders(imdbID.String, typ.String)
		if rawResults != nil {
			db.Exec("UPDATE items SET providers_fi=? WHERE id=?", providerCacheJSON(rawResults), id)
			updatedAt = time.Now().UTC().Format(time.RFC3339)
		}
	}

	result := processProviders(rawResults, country, imdbID.String)
	if country == justWatchCountry {
		links := loadWatchLinks(linksJSON)
		attachWatchLinks(result.Providers, links)
		attachWatchLinks(result.Rent, links)
	}
	result.Source = "TMDB / JustWatch"
	result.UpdatedAt = updatedAt
	jsonResp(w, result)
}

func fetchTrailerKey(imdbID, typ string) string {
	tmdbID, mtype := findTMDB(imdbID, typ)
	if tmdbID == 0 {
		return ""
	}
	var result map[string]any
	tmdbGet(fmt.Sprintf("/3/%s/%d/videos?language=en-US", mtype, tmdbID), &result)
	videos, _ := result["results"].([]any)
	for _, kind := range []string{"Trailer", "Teaser"} {
		for _, v := range videos {
			vm, _ := v.(map[string]any)
			if key := str(vm["key"]); vm["site"] == "YouTube" && vm["type"] == kind && validYouTubeKey(key) {
				return key
			}
		}
	}
	return ""
}

var youTubeKey = regexp.MustCompile(`^[A-Za-z0-9_-]{6,32}$`)

// validYouTubeKey reports whether key looks like a YouTube video id. Clients
// put it into embed URLs and app paths, so nothing else may pass as one.
func validYouTubeKey(key string) bool { return youTubeKey.MatchString(key) }

func handleTrailer(w http.ResponseWriter, r *http.Request, id string) {
	var imdbID, typ, trailerKey sql.NullString
	row := db.QueryRow("SELECT imdb_id, type, trailer_key FROM items WHERE id=?", id)
	if err := row.Scan(&imdbID, &typ, &trailerKey); err != nil {
		jsonResp(w, map[string]any{"key": nil})
		return
	}
	// Return cached trailer key if available
	if trailerKey.Valid && validYouTubeKey(trailerKey.String) {
		jsonResp(w, map[string]any{"key": trailerKey.String})
		return
	}
	// Fetch from TMDB and cache result
	key := fetchTrailerKey(imdbID.String, typ.String)
	if key != "" {
		db.Exec("UPDATE items SET trailer_key=? WHERE id=?", key, id)
	} else {
		// Store empty string to mark as checked (avoid re-fetching every time)
		db.Exec("UPDATE items SET trailer_key='' WHERE id=?", id)
	}
	if key == "" {
		jsonResp(w, map[string]any{"key": nil})
		return
	}
	jsonResp(w, map[string]any{"key": key})
}

func handleSimilar(w http.ResponseWriter, r *http.Request, id string) {
	row := db.QueryRow("SELECT imdb_id, type FROM items WHERE id=?", id)
	var imdbID, typ sql.NullString
	if err := row.Scan(&imdbID, &typ); err != nil {
		jsonResp(w, []any{})
		return
	}
	tmdbID, mtype := findTMDB(imdbID.String, typ.String)
	if tmdbID == 0 {
		jsonResp(w, []any{})
		return
	}

	var result map[string]any
	tmdbGet(fmt.Sprintf("/3/%s/%d/recommendations?language=en-US&page=1", mtype, tmdbID), &result)
	items, _ := result["results"].([]any)
	var out []map[string]any
	for _, item := range items {
		m, _ := item.(map[string]any)
		poster, _ := m["poster_path"].(string)
		if poster == "" {
			continue
		}
		title := str(m["title"])
		if title == "" {
			title = str(m["name"])
		}
		year := str(m["release_date"])
		if year == "" {
			year = str(m["first_air_date"])
		}
		if len(year) > 4 {
			year = year[:4]
		}
		rating, _ := m["vote_average"].(float64)
		out = append(out, map[string]any{
			"tmdb_id": m["id"], "title": title, "year": year,
			"poster": "https://image.tmdb.org/t/p/w300" + poster,
			"rating": fmt.Sprintf("%.1f", rating), "media_type": mtype,
		})
	}
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	if len(out) > 12 {
		out = out[:12]
	}
	if out == nil {
		out = []map[string]any{}
	}
	jsonResp(w, out)
}

func handleTMDBPreview(w http.ResponseWriter, r *http.Request) {
	parts := strings.TrimPrefix(r.URL.Path, "/api/tmdb-preview/")
	segs := strings.SplitN(parts, "/", 2)
	if len(segs) < 2 {
		jsonErr(w, 400, "need /api/tmdb-preview/{type}/{tmdb_id}")
		return
	}
	mtype := segs[0]
	tmdbID, err := strconv.ParseInt(segs[1], 10, 64)
	if (mtype != "movie" && mtype != "tv") || err != nil || tmdbID <= 0 {
		jsonErr(w, 400, "need /api/tmdb-preview/{movie|tv}/{tmdb_id}")
		return
	}

	// Fetch details
	var detail map[string]any
	tmdbGet(fmt.Sprintf("/3/%s/%d?language=en-US&append_to_response=credits", mtype, tmdbID), &detail)
	if detail == nil {
		jsonErr(w, 404, "not found")
		return
	}
	directors, cast := previewCredits(detail)

	title := str(detail["title"])
	if title == "" {
		title = str(detail["name"])
	}
	year := str(detail["release_date"])
	if year == "" {
		year = str(detail["first_air_date"])
	}
	poster, _ := detail["poster_path"].(string)
	rating, _ := detail["vote_average"].(float64)
	overview := str(detail["overview"])
	var genres []string
	if gs, ok := detail["genres"].([]any); ok {
		for _, g := range gs {
			if gm, ok := g.(map[string]any); ok {
				genres = append(genres, str(gm["name"]))
			}
		}
	}
	runtime, _ := detail["runtime"].(float64)

	// Fetch trailer
	var videos map[string]any
	tmdbGet(fmt.Sprintf("/3/%s/%d/videos?language=en-US", mtype, tmdbID), &videos)
	trailerKey := ""
	if vids, ok := videos["results"].([]any); ok {
		for _, v := range vids {
			vm, _ := v.(map[string]any)
			if key := str(vm["key"]); str(vm["type"]) == "Trailer" && str(vm["site"]) == "YouTube" && validYouTubeKey(key) {
				trailerKey = key
				break
			}
		}
	}

	// Get IMDb ID
	imdbID := str(detail["imdb_id"])
	if imdbID == "" {
		var extIDs map[string]any
		tmdbGet(fmt.Sprintf("/3/%s/%d/external_ids", mtype, tmdbID), &extIDs)
		if extIDs != nil {
			imdbID = str(extIDs["imdb_id"])
		}
	}

	out := map[string]any{
		"title": title, "year": year, "overview": overview,
		"poster": "", "rating": fmt.Sprintf("%.1f", rating),
		"genres": genres, "runtime": int(runtime),
		"trailer_key": trailerKey, "imdb_id": imdbID,
		"directors": directors, "cast": cast,
	}
	if mtype == "tv" {
		out["director_label"] = "Created by"
	} else {
		out["director_label"] = "Director"
	}
	if poster != "" {
		out["poster"] = "https://image.tmdb.org/t/p/w500" + poster
	}
	jsonResp(w, out)
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")

	// Extract year if last word is 4 digits (e.g. "rooster 2026")
	year := ""
	parts := strings.Fields(q)
	if len(parts) > 1 {
		last := parts[len(parts)-1]
		if len(last) == 4 && last[0] >= '1' && last[0] <= '2' {
			allDigits := true
			for _, c := range last {
				if c < '0' || c > '9' {
					allDigits = false
				}
			}
			if allDigits {
				year = last
				q = strings.Join(parts[:len(parts)-1], " ")
			}
		}
	}

	type omdbResp struct {
		Search       []map[string]any `json:"Search"`
		TotalResults string           `json:"totalResults"`
		Response     string           `json:"Response"`
	}

	fetchPage := func(page string) []map[string]any {
		var result omdbResp
		params := map[string]string{"apikey": omdbKey, "s": q, "page": page}
		if year != "" {
			params["y"] = year
		}
		omdbFetch(params, &result)
		if result.Response == "True" {
			return result.Search
		}
		return nil
	}

	// Fetch pages 1 and 2 in parallel
	ch1 := make(chan []map[string]any, 1)
	ch2 := make(chan []map[string]any, 1)
	go func() { ch1 <- fetchPage("1") }()
	go func() { ch2 <- fetchPage("2") }()

	p1, p2 := <-ch1, <-ch2
	combined := append(p1, p2...)
	if combined == nil {
		combined = []map[string]any{}
	}

	jsonResp(w, map[string]any{"Search": combined, "Response": "True"})
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	var total, watched, watching, wantToWatch, dropped, movies, series int
	db.QueryRow("SELECT COUNT(*) FROM items").Scan(&total)
	db.QueryRow("SELECT COUNT(*) FROM items WHERE status='watched'").Scan(&watched)
	db.QueryRow("SELECT COUNT(*) FROM items WHERE status='watching'").Scan(&watching)
	db.QueryRow("SELECT COUNT(*) FROM items WHERE status='want_to_watch'").Scan(&wantToWatch)
	db.QueryRow("SELECT COUNT(*) FROM items WHERE status='dropped'").Scan(&dropped)
	db.QueryRow("SELECT COUNT(*) FROM items WHERE type='movie'").Scan(&movies)
	db.QueryRow("SELECT COUNT(*) FROM items WHERE type='series'").Scan(&series)
	stats := map[string]any{
		"total": total, "watched": watched, "watching": watching,
		"want_to_watch": wantToWatch, "dropped": dropped,
		"movies": movies, "series": series,
	}
	var avg sql.NullFloat64
	db.QueryRow("SELECT ROUND(AVG(personal_rating),1) FROM items WHERE personal_rating IS NOT NULL").Scan(&avg)
	if avg.Valid {
		stats["avg_personal_rating"] = avg.Float64
	}
	jsonResp(w, stats)
}

func handleKeyStatus(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, map[string]bool{"omdb_key_set": omdbKey != ""})
}
