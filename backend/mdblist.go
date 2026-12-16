package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// MDBList supplies the ratings OMDb stopped returning (Rotten Tomatoes) plus
// RT audience (Popcornmeter), Letterboxd and Trakt. Free tier: 1,000 requests
// a day and 1,000 per five minutes, shared by every key on the account.

const (
	mdblistBaseURL    = "https://api.mdblist.com"
	mdblistStaleAfter = 7 * 24 * time.Hour
	// Titles still missing IMDb or RT (usually new releases) are re-checked daily.
	mdblistMissingAfter = 20 * time.Hour
	mdblistNightlyCap   = 400
	mdblistRequestGap   = 350 * time.Millisecond
	mdblistHTTPTimeout  = 15 * time.Second
)

var (
	mdblistKey    string
	mdblistClient = &http.Client{Timeout: mdblistHTTPTimeout}
	mdblistURL    = mdblistBaseURL
)

// mdblistRatings holds provider text in the same shape the library already
// stores: RT/Popcorn/Trakt as "83%", Letterboxd as "4.2" (out of 5).
// IMDb "6.7" and Metacritic "43" only fill gaps OMDb leaves (it lags on new
// releases). An empty field means MDBList has no value for that source.
type mdblistRatings struct {
	RT, RTAudience, Letterboxd, Trakt, IMDb, Metascore string
}

type mdblistResponse struct {
	Ratings []struct {
		Source string   `json:"source"`
		Value  *float64 `json:"value"`
	} `json:"ratings"`
	Error string `json:"error"`
}

func mdblistMediaType(itemType string) string {
	if itemType == "series" {
		return "show"
	}
	return "movie"
}

func percentText(v float64) string { return strconv.Itoa(int(math.Round(v))) + "%" }

func parseMDBListRatings(body []byte) (mdblistRatings, error) {
	var resp mdblistResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return mdblistRatings{}, err
	}
	if resp.Error != "" {
		return mdblistRatings{}, fmt.Errorf("mdblist: %s", resp.Error)
	}
	var out mdblistRatings
	for _, r := range resp.Ratings {
		if r.Value == nil || *r.Value <= 0 {
			continue
		}
		v := *r.Value
		switch r.Source {
		case "tomatoes":
			if v <= 100 {
				out.RT = percentText(v)
			}
		case "popcorn":
			if v <= 100 {
				out.RTAudience = percentText(v)
			}
		case "trakt":
			if v <= 100 {
				out.Trakt = percentText(v)
			}
		case "imdb":
			if v <= 10 {
				out.IMDb = strconv.FormatFloat(math.Round(v*10)/10, 'f', 1, 64)
			}
		case "metacritic":
			if v <= 100 {
				out.Metascore = strconv.Itoa(int(math.Round(v)))
			}
		case "letterboxd":
			if v <= 5 {
				out.Letterboxd = strconv.FormatFloat(math.Round(v*10)/10, 'f', 1, 64)
			}
		}
	}
	return out, nil
}

func fetchMDBListRatings(imdbID, itemType string) (mdblistRatings, error) {
	if mdblistKey == "" {
		return mdblistRatings{}, fmt.Errorf("MDBLIST_API_KEY not set")
	}
	endpoint := fmt.Sprintf("%s/imdb/%s/%s?apikey=%s", mdblistURL, mdblistMediaType(itemType), url.PathEscape(imdbID), url.QueryEscape(mdblistKey))
	resp, err := mdblistClient.Get(endpoint)
	if err != nil {
		return mdblistRatings{}, fmt.Errorf("mdblist request failed")
	}
	defer resp.Body.Close()
	var body json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return mdblistRatings{}, fmt.Errorf("mdblist: HTTP %d, unreadable body", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusNotFound {
		return mdblistRatings{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return mdblistRatings{}, fmt.Errorf("mdblist: HTTP %d", resp.StatusCode)
	}
	return parseMDBListRatings(body)
}

// storeMDBListRatings writes what MDBList knows. A missing value never erases a
// stored score (OMDb-era RT scores stay), and the check time is always recorded.
// It reports whether the RT critic score appeared for the first time.
func storeMDBListRatings(id int64, r mdblistRatings) (newRT bool) {
	var previous sql.NullString
	db.QueryRow("SELECT rt_score FROM items WHERE id=?", id).Scan(&previous)
	db.Exec(`UPDATE items SET
		rt_score    = COALESCE(NULLIF(?, ''), rt_score),
		rt_audience = COALESCE(NULLIF(?, ''), rt_audience),
		letterboxd  = COALESCE(NULLIF(?, ''), letterboxd),
		trakt       = COALESCE(NULLIF(?, ''), trakt),
		imdb_rating = CASE WHEN COALESCE(imdb_rating, '') IN ('', 'N/A') AND ? != '' THEN ? ELSE imdb_rating END,
		metascore   = CASE WHEN COALESCE(metascore, '') IN ('', 'N/A') AND ? != '' THEN ? ELSE metascore END,
		mdblist_checked = ?
		WHERE id=?`, r.RT, r.RTAudience, r.Letterboxd, r.Trakt, r.IMDb, r.IMDb, r.Metascore, r.Metascore, nowHel(), id)
	had := previous.Valid && previous.String != "" && previous.String != "N/A"
	return !had && r.RT != ""
}

type mdblistTarget struct {
	id               int64
	imdb, typ, title string
}

// refreshMDBListRatings updates never-checked titles first, then the stalest,
// up to limit requests. Returns checked, newly found RT scores and failures.
func refreshMDBListRatings(limit int, notify bool) (checked, newRT, failed int) {
	if mdblistKey == "" {
		return 0, 0, 0
	}
	now := time.Now().In(helsinki)
	cutoff := now.Add(-mdblistStaleAfter).Format("2006-01-02 15:04:05")
	missingCutoff := now.Add(-mdblistMissingAfter).Format("2006-01-02 15:04:05")
	rows, err := db.Query(`SELECT id, imdb_id, COALESCE(type,''), COALESCE(title,'') FROM items
		WHERE imdb_id IS NOT NULL AND imdb_id != '' AND (mdblist_checked IS NULL OR mdblist_checked < ?
			OR (mdblist_checked < ? AND (COALESCE(rt_score,'') IN ('', 'N/A') OR COALESCE(imdb_rating,'') IN ('', 'N/A'))))
		ORDER BY mdblist_checked IS NOT NULL, mdblist_checked, id LIMIT ?`, cutoff, missingCutoff, limit)
	if err != nil {
		log.Printf("[mdblist] query failed: %v", err)
		return 0, 0, 0
	}
	var targets []mdblistTarget
	for rows.Next() {
		var t mdblistTarget
		rows.Scan(&t.id, &t.imdb, &t.typ, &t.title)
		targets = append(targets, t)
	}
	rows.Close()
	for i, t := range targets {
		if i > 0 {
			time.Sleep(mdblistRequestGap)
		}
		r, err := fetchMDBListRatings(t.imdb, t.typ)
		if err != nil {
			failed++
			log.Printf("[mdblist] %s: %v", t.title, err)
			if failed >= 5 && checked == 0 {
				log.Printf("[mdblist] stopping after %d failures in a row", failed)
				break
			}
			continue
		}
		checked++
		if storeMDBListRatings(t.id, r) {
			newRT++
			if notify {
				addNotification(t.id, "rt_score", "🍅 RT score: "+t.title+" → "+r.RT)
			}
		}
	}
	log.Printf("[mdblist] ratings: %d checked, %d new RT scores, %d failed", checked, newRT, failed)
	return checked, newRT, failed
}

func refreshItemMDBList(id int64, imdbID, itemType string) {
	if mdblistKey == "" || imdbID == "" {
		return
	}
	r, err := fetchMDBListRatings(imdbID, itemType)
	if err != nil {
		log.Printf("[mdblist] %s: %v", imdbID, err)
		return
	}
	storeMDBListRatings(id, r)
}
