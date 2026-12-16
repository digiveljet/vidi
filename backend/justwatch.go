package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// JustWatch supplies per-title links into each streaming service (TMDB's
// watch-provider feed has names and logos only). Its GraphQL API is unofficial:
// if it fails or changes, titles simply keep their provider logos without links.
// JustWatch package IDs match TMDB provider IDs (Netflix 8, Prime Video 119, ...).

const (
	justWatchCountry    = "FI"
	justWatchStaleAfter = 7 * 24 * time.Hour
	justWatchNightlyCap = 400
	justWatchRequestGap = 600 * time.Millisecond
)

var (
	justWatchURL    = "https://apis.justwatch.com/graphql"
	justWatchClient = &http.Client{Timeout: 15 * time.Second}
)

// watchLink holds one service's links for a title: web for browsers, ios and
// tvos for the Apple apps (custom schemes such as nflx:// or universal links).
type watchLink struct {
	Web  string `json:"web,omitempty"`
	IOS  string `json:"ios,omitempty"`
	TVOS string `json:"tvos,omitempty"`
	Name string `json:"name,omitempty"`
}

type watchLinksCache struct {
	V       int                  `json:"v"`
	Country string               `json:"country"`
	Checked string               `json:"checked"`
	Links   map[string]watchLink `json:"links"`
}

const justWatchQuery = `query($c:Country!,$l:Language!,$f:TitleFilter){popularTitles(country:$c,first:6,filter:$f){edges{node{objectType content(country:$c,language:$l){title originalReleaseYear externalIds{imdbId}} offers(country:$c,platform:WEB){standardWebURL ios:deeplinkURL(platform:IOS) tvos:deeplinkURL(platform:TVOS) package{packageId clearName}}}}}}`

type justWatchResponse struct {
	Data struct {
		PopularTitles struct {
			Edges []struct {
				Node struct {
					ObjectType string `json:"objectType"`
					Content    struct {
						Title       string `json:"title"`
						Year        int    `json:"originalReleaseYear"`
						ExternalIDs struct {
							IMDb string `json:"imdbId"`
						} `json:"externalIds"`
					} `json:"content"`
					Offers []struct {
						Web     string `json:"standardWebURL"`
						IOS     string `json:"ios"`
						TVOS    string `json:"tvos"`
						Package struct {
							ID   int    `json:"packageId"`
							Name string `json:"clearName"`
						} `json:"package"`
					} `json:"offers"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"popularTitles"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// safeWebURL keeps only absolute https links, for browsers and web fallbacks.
func safeWebURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 2048 {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return ""
	}
	return raw
}

// Schemes a browser or web view treats specially. A streaming service's own app
// scheme (nflx://, viaplay://) is none of these.
var browserSchemes = map[string]bool{
	"http": true, "javascript": true, "vbscript": true, "data": true, "blob": true, "file": true,
	"filesystem": true, "about": true, "intent": true, "ftp": true, "ws": true, "wss": true,
}

// safeAppURL keeps https links and the app schemes JustWatch uses for the Apple
// apps; anything a browser would act on is dropped before it reaches a client.
func safeAppURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 2048 {
		return ""
	}
	i := strings.Index(raw, "://")
	if i <= 0 {
		return ""
	}
	scheme := strings.ToLower(raw[:i])
	if scheme == "https" {
		return safeWebURL(raw)
	}
	if browserSchemes[scheme] || scheme[0] < 'a' || scheme[0] > 'z' {
		return ""
	}
	for _, r := range scheme {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '+' || r == '-' || r == '.') {
			return ""
		}
	}
	return raw
}

// justWatchTitle is the library title a JustWatch search is for.
type justWatchTitle struct {
	title, imdbID, year string
}

// leadingYear returns the first four-digit year in s ("2019", "2019–2022").
func leadingYear(s string) int {
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return 0
	}
	y, err := strconv.Atoi(s[:4])
	if err != nil {
		return 0
	}
	return y
}

// parseJustWatchLinks picks the result whose IMDb id matches and returns its
// links keyed by package id. JustWatch lacks IMDb ids for some titles (often
// recent or Nordic ones); those match on the exact title and release year
// instead, but only when no result carries the IMDb id. found=false means
// JustWatch has no such title.
func parseJustWatchLinks(body []byte, want justWatchTitle) (map[string]watchLink, bool, error) {
	var resp justWatchResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, false, err
	}
	if len(resp.Errors) > 0 {
		return nil, false, fmt.Errorf("justwatch: %s", resp.Errors[0].Message)
	}
	edges := resp.Data.PopularTitles.Edges
	match := -1
	for i, e := range edges {
		if strings.EqualFold(e.Node.Content.ExternalIDs.IMDb, want.imdbID) {
			match = i
			break
		}
	}
	if match < 0 {
		wantTitle, wantYear := normalizeProviderName(want.title), leadingYear(want.year)
		for i, e := range edges {
			c := e.Node.Content
			if c.ExternalIDs.IMDb == "" && wantTitle != "" && wantYear > 0 &&
				c.Year == wantYear && normalizeProviderName(c.Title) == wantTitle {
				match = i
				break
			}
		}
	}
	for i, e := range edges {
		if i != match {
			continue
		}
		links := map[string]watchLink{}
		for _, o := range e.Node.Offers {
			key := strconv.Itoa(o.Package.ID)
			if o.Package.ID == 0 {
				continue
			}
			if _, seen := links[key]; seen {
				continue // RENT and BUY of one service share a link; keep the first
			}
			l := watchLink{Web: safeWebURL(o.Web), IOS: safeAppURL(o.IOS), TVOS: safeAppURL(o.TVOS), Name: o.Package.Name}
			if l.Web != "" || l.IOS != "" || l.TVOS != "" {
				links[key] = l
			}
		}
		return links, true, nil
	}
	return map[string]watchLink{}, false, nil
}

func fetchJustWatchLinks(want justWatchTitle) (map[string]watchLink, bool, error) {
	if want.title == "" || want.imdbID == "" {
		return nil, false, nil
	}
	payload, _ := json.Marshal(map[string]any{
		"query": justWatchQuery,
		"variables": map[string]any{
			"c": justWatchCountry, "l": "fi",
			"f": map[string]any{"searchQuery": want.title},
		},
	})
	req, _ := http.NewRequest(http.MethodPost, justWatchURL, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Vidi/1.0 (personal movie library)")
	resp, err := justWatchClient.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("justwatch request failed")
	}
	defer resp.Body.Close()
	var body json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, false, fmt.Errorf("justwatch: HTTP %d, unreadable body", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("justwatch: HTTP %d", resp.StatusCode)
	}
	return parseJustWatchLinks(body, want)
}

func storeWatchLinks(id int64, links map[string]watchLink) {
	if links == nil {
		links = map[string]watchLink{}
	}
	b, err := json.Marshal(watchLinksCache{V: 1, Country: justWatchCountry, Checked: nowHel(), Links: links})
	if err == nil {
		db.Exec("UPDATE items SET watch_links=? WHERE id=?", string(b), id)
	}
}

func loadWatchLinks(raw sql.NullString) map[string]watchLink {
	if !raw.Valid || raw.String == "" {
		return nil
	}
	var c watchLinksCache
	if json.Unmarshal([]byte(raw.String), &c) != nil || c.Country != justWatchCountry {
		return nil
	}
	return c.Links
}

func normalizeProviderName(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// attachWatchLinks adds web/ios/tvos fields to provider entries, matched by
// provider id and, failing that, by name.
func attachWatchLinks(providers []map[string]string, links map[string]watchLink) {
	if len(links) == 0 {
		return
	}
	byName := map[string]watchLink{}
	for _, l := range links {
		if l.Name != "" {
			byName[normalizeProviderName(l.Name)] = l
		}
	}
	for _, p := range providers {
		l, ok := links[p["id"]]
		if !ok {
			l, ok = byName[normalizeProviderName(p["name"])]
		}
		if !ok {
			continue
		}
		// Checked again on the way out: links cached by older versions were
		// stored under looser rules.
		if web := safeWebURL(l.Web); web != "" {
			p["web"] = web
		}
		if ios := safeAppURL(l.IOS); ios != "" {
			p["ios"] = ios
		}
		if tvos := safeAppURL(l.TVOS); tvos != "" {
			p["tvos"] = tvos
		}
	}
}

type watchLinkTarget struct {
	id                     int64
	imdb, title, typ, year string
}

// refreshWatchLinks fetches never-checked titles first, then the stalest.
func refreshWatchLinks(limit int) (checked, matched, failed int) {
	cutoff := time.Now().In(helsinki).Add(-justWatchStaleAfter).Format("2006-01-02 15:04:05")
	rows, err := db.Query(`SELECT id, imdb_id, COALESCE(title,''), COALESCE(type,''), COALESCE(year,'') FROM items
		WHERE imdb_id IS NOT NULL AND imdb_id != '' AND COALESCE(title,'') != ''
		  AND (watch_links IS NULL OR json_extract(watch_links, '$.checked') < ?)
		ORDER BY watch_links IS NOT NULL, json_extract(watch_links, '$.checked'), id LIMIT ?`, cutoff, limit)
	if err != nil {
		log.Printf("[watch-links] query failed: %v", err)
		return 0, 0, 0
	}
	var targets []watchLinkTarget
	for rows.Next() {
		var t watchLinkTarget
		rows.Scan(&t.id, &t.imdb, &t.title, &t.typ, &t.year)
		targets = append(targets, t)
	}
	rows.Close()
	for i, t := range targets {
		if i > 0 {
			time.Sleep(justWatchRequestGap)
		}
		links, found, err := fetchJustWatchLinks(justWatchTitle{t.title, t.imdb, t.year})
		if err != nil {
			failed++
			log.Printf("[watch-links] %s: %v", t.title, err)
			if failed >= 5 && checked == 0 {
				log.Printf("[watch-links] stopping after %d failures in a row", failed)
				break
			}
			continue
		}
		checked++
		if found {
			matched++
		}
		storeWatchLinks(t.id, links)
	}
	log.Printf("[watch-links] %d checked, %d matched on JustWatch, %d failed", checked, matched, failed)
	return checked, matched, failed
}

func refreshItemWatchLinks(id int64, title, imdbID, year string) {
	links, _, err := fetchJustWatchLinks(justWatchTitle{title, imdbID, year})
	if err != nil {
		log.Printf("[watch-links] %s: %v", title, err)
		return
	}
	storeWatchLinks(id, links)
}
