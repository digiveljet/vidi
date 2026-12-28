package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var (
	db         *sql.DB
	omdbKey    string
	tmdbToken  string
	helsinki   *time.Location
	tmdbClient = &http.Client{Timeout: 15 * time.Second}
	refreshMu  sync.Mutex
)

func nowHel() string {
	return time.Now().In(helsinki).Format("2006-01-02 15:04:05")
}

func main() {
	// Read the optional protected app config before validating SSO or binding.
	if err := loadSSOConfigFile(); err != nil {
		log.Fatal(err)
	}
	// Reject invalid security configuration before opening or migrating data.
	sso, configErr := loadSSOConfig(os.Getenv)
	if configErr != nil {
		log.Fatal(configErr)
	}
	if sso.open, configErr = loadOpenGuard(os.Getenv); configErr != nil {
		log.Fatal(configErr)
	}
	var tzErr error
	helsinki, tzErr = time.LoadLocation("Europe/Helsinki")
	if tzErr != nil {
		helsinki = time.UTC
	}

	loadEnv(os.ExpandEnv("$HOME/.secrets/omdb.env"))
	loadEnv(os.ExpandEnv("$HOME/.secrets/tmdb.env"))
	loadEnv(os.ExpandEnv("$HOME/.secrets/mdblist.env"))
	mdblistKey = os.Getenv("MDBLIST_API_KEY")
	omdbKey = os.Getenv("OMDB_API_KEY")
	tmdbToken = os.Getenv("TMDB_READ_TOKEN")

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join(filepath.Dir(os.Args[0]), "movies.db")
		if _, e := os.Stat(dbPath); e != nil {
			dbPath = "movies.db"
		}
	}
	var err error
	db, err = sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	initDB()
	initMachineTokens()
	sso.machineToken = lookupMachineToken

	// Background: refresh items still using old providers cache format
	go migrateOldProviderCaches()

	// Nightly metadata refresh (posters + trailers)
	go backfillTMDBIDs()
	go nightlyRefreshLoop()
	// Fill ratings for titles MDBList has never checked (or not this week) without
	// waiting for 03:00; quiet, so a first backfill doesn't flood notifications.
	go func() {
		time.Sleep(20 * time.Second)
		refreshMDBListRatings(mdblistNightlyCap, false)
		refreshWatchLinks(justWatchNightlyCap)
	}()

	mux := http.NewServeMux()

	// API routes
	// Ensure posters dir exists
	os.MkdirAll("posters", 0755)

	mux.HandleFunc("/posters/", servePosters("posters"))
	mux.HandleFunc("/api/machine-tokens", handleMachineTokens(sso))
	mux.HandleFunc("/api/machine-tokens/", handleMachineTokens(sso))
	mux.HandleFunc("/api/items", handleItems)
	mux.HandleFunc("/api/items/by-slug/", handleItemBySlug)
	mux.HandleFunc("/api/items/", handleItem)
	mux.HandleFunc("/api/search", handleSearch)
	mux.HandleFunc("/api/library-ids", handleLibraryIDs)
	// Preview is read-only: never inserts into the library.
	mux.HandleFunc("/api/search-preview", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			jsonErr(w, 405, "GET required")
			return
		}
		id := r.URL.Query().Get("imdb_id")
		if !strings.HasPrefix(id, "tt") {
			jsonErr(w, 400, "IMDb ID required")
			return
		}
		data, err := titleData(id, "", "")
		if errors.Is(err, errTitleNotFound) {
			jsonErr(w, 404, "Title not found")
			return
		}
		if err != nil {
			jsonErr(w, 502, "Could not load preview")
			return
		}
		jsonResp(w, data)
	})
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/api/version", handleVersion)
	mux.HandleFunc("/api/notifications", handleNotifications)
	mux.HandleFunc("/api/notifications/unread", handleNotificationsUnread)
	mux.HandleFunc("/api/key-status", handleKeyStatus)
	mux.HandleFunc("/api/providers/refresh-all", handleRefreshAll)
	mux.HandleFunc("/api/metadata/posters/refresh", handlePosterAudit)
	mux.HandleFunc("/api/metadata/posters/missing", handleMissingPosters)
	mux.HandleFunc("/api/metadata/ratings/missing", handleMissingRatings)
	mux.HandleFunc("/api/metadata/refresh-all", handleMetadataRefreshAll)
	mux.HandleFunc("/api/tmdb-preview/", handleTMDBPreview)
	mux.HandleFunc("/api/episodes/", handleEpisodes)
	mux.HandleFunc("/api/discover/trending", handleDiscoverTrending)
	mux.HandleFunc("/api/discover/streaming-fi", handleDiscoverStreamingFI)
	mux.HandleFunc("/api/discover/picks", handleDiscoverPicks)
	mux.HandleFunc("/api/discover/upcoming", handleDiscoverUpcoming)
	mux.HandleFunc("/api/person", handlePerson)
	mux.HandleFunc("/api/person/", handlePerson)

	// Static SPA
	distDir := "frontend/dist"
	indexHTML, e := os.ReadFile(filepath.Join(distDir, "index.html"))
	if e != nil {
		log.Printf("warning: %s not found; build the UI with `cd frontend && bun run build`", distDir)
	}
	// Read once: a rebuilt UI whose inline script changed needs a restart.
	csp := contentSecurityPolicy(indexHTML)
	mux.HandleFunc("/", serveApp(distDir))

	address := appAddress()
	log.Printf("Vidi %s running on %s (db: %s, SSO enabled: %t)", appVersion(), address, dbPath, sso.enabled)
	srv := &http.Server{
		Addr:              address,
		Handler:           sso.wrap(securityHeaders(csp, limitRequestBodies(mux))),
		ReadHeaderTimeout: 10 * time.Second,
		// Long enough for a 20 MB poster on a slow connection. There is no
		// WriteTimeout: a manual metadata refresh answers only when it is done.
		ReadTimeout:    2 * time.Minute,
		IdleTimeout:    2 * time.Minute,
		MaxHeaderBytes: 64 << 10,
	}
	log.Fatal(srv.ListenAndServe())
}

const maxJSONBody = 1 << 20

// limitRequestBodies caps every request body; the poster upload sets its own,
// larger limit.
func limitRequestBodies(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !(r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/poster")) {
			r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
		}
		next.ServeHTTP(w, r)
	})
}

// decodeJSONBody reads a JSON request body into v. An empty body leaves v as it
// is. On failure it answers the request and returns false.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(r.Body).Decode(v)
	if err == nil || errors.Is(err, io.EOF) {
		return true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		jsonErr(w, http.StatusRequestEntityTooLarge, "Request body is too large")
		return false
	}
	jsonErr(w, http.StatusBadRequest, "Send a JSON object")
	return false
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// serverError logs what went wrong and tells the client only that it did, so
// database and upstream details stay out of responses.
func serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("[error] %s %s: %v", r.Method, r.URL.Path, err)
	jsonErr(w, http.StatusInternalServerError, "Something went wrong. The server log has the details.")
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
