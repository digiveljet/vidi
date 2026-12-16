package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const matrixRatingsJSON = `{"title":"The Matrix","ratings":[
 {"source":"imdb","value":8.7,"score":87},
 {"source":"metacritic","value":73,"score":73},
 {"source":"trakt","value":87,"score":87},
 {"source":"tomatoes","value":83,"score":83,"fresh":1},
 {"source":"popcorn","value":85.4,"score":85},
 {"source":"letterboxd","value":4.24,"score":84},
 {"source":"rogerebert","value":3.0,"score":null},
 {"source":"myanimelist","value":null,"score":null}]}`

func TestParseMDBListRatings(t *testing.T) {
	got, err := parseMDBListRatings([]byte(matrixRatingsJSON))
	if err != nil {
		t.Fatal(err)
	}
	want := mdblistRatings{RT: "83%", RTAudience: "85%", Letterboxd: "4.2", Trakt: "87%", IMDb: "8.7", Metascore: "73"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	empty, err := parseMDBListRatings([]byte(`{"ratings":[{"source":"tomatoes","value":null},{"source":"letterboxd","value":0},{"source":"popcorn","value":140}]}`))
	if err != nil || empty != (mdblistRatings{}) {
		t.Fatalf("missing, zero and out-of-range values must be dropped: %+v %v", empty, err)
	}
	if _, err := parseMDBListRatings([]byte(`{"error":"Invalid API key"}`)); err == nil {
		t.Fatal("API error must be returned")
	}
}

func setupMDBListTest(t *testing.T) {
	t.Helper()
	if helsinki == nil {
		helsinki = time.UTC
	}
	previous, previousKey, previousURL := db, mdblistKey, mdblistURL
	var err error
	db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close(); db, mdblistKey, mdblistURL = previous, previousKey, previousURL })
	initDB()
}

func TestStoreMDBListRatingsKeepsExistingScores(t *testing.T) {
	setupMDBListTest(t)
	db.Exec(`INSERT INTO items (id, imdb_id, title, rt_score, letterboxd, imdb_rating, metascore) VALUES (1, 'tt1', 'Kept', '91%', '3.9', '8.0', '70'), (2, 'tt2', 'New', 'N/A', NULL, 'N/A', 'N/A')`)

	if storeMDBListRatings(1, mdblistRatings{RTAudience: "80%", IMDb: "7.1", Metascore: "40"}) {
		t.Fatal("a title that already had RT must not report a new score")
	}
	if !storeMDBListRatings(2, mdblistRatings{RT: "64%", Trakt: "70%", IMDb: "6.7", Metascore: "43"}) {
		t.Fatal("RT replacing N/A must report a new score")
	}

	var rt, rta, lb, checked sql.NullString
	db.QueryRow(`SELECT rt_score, rt_audience, letterboxd, mdblist_checked FROM items WHERE id=1`).Scan(&rt, &rta, &lb, &checked)
	if rt.String != "91%" || rta.String != "80%" || lb.String != "3.9" || !checked.Valid {
		t.Fatalf("item 1 = %v %v %v %v", rt, rta, lb, checked)
	}
	var imdb, meta sql.NullString
	db.QueryRow(`SELECT imdb_rating, metascore FROM items WHERE id=1`).Scan(&imdb, &meta)
	if imdb.String != "8.0" || meta.String != "70" {
		t.Fatalf("OMDb IMDb/Metacritic must win when present: %v %v", imdb, meta)
	}
	var trakt sql.NullString
	db.QueryRow(`SELECT rt_score, trakt, imdb_rating, metascore FROM items WHERE id=2`).Scan(&rt, &trakt, &imdb, &meta)
	if rt.String != "64%" || trakt.String != "70%" || imdb.String != "6.7" || meta.String != "43" {
		t.Fatalf("item 2 = %v %v %v %v", rt, trakt, imdb, meta)
	}
}

func TestRefreshMDBListRatingsUsesShowEndpointAndSkipsFresh(t *testing.T) {
	setupMDBListTest(t)
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Query().Get("apikey") != "test-key" {
			w.WriteHeader(401)
			fmt.Fprint(w, `{"error":"bad key"}`)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/tt404") {
			w.WriteHeader(404)
			fmt.Fprint(w, `{"error":"not found"}`)
			return
		}
		fmt.Fprint(w, matrixRatingsJSON)
	}))
	defer srv.Close()
	mdblistKey, mdblistURL = "test-key", srv.URL

	db.Exec(`INSERT INTO items (id, imdb_id, title, type, mdblist_checked) VALUES
		(1, 'tt1', 'Movie', 'movie', NULL),
		(2, 'tt2', 'Show', 'series', NULL),
		(3, 'tt404', 'Unknown', 'movie', NULL),
		(4, 'tt4', 'Fresh', 'movie', datetime('now', '+1 day')),
		(5, '', 'No IMDb', 'movie', NULL)`)

	checked, newRT, failed := refreshMDBListRatings(10, false)
	if checked != 3 || newRT != 2 || failed != 0 {
		t.Fatalf("checked=%d newRT=%d failed=%d", checked, newRT, failed)
	}
	want := []string{"/imdb/movie/tt1", "/imdb/show/tt2", "/imdb/movie/tt404"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Fatalf("paths = %v", paths)
	}
	var checkedAt sql.NullString
	db.QueryRow(`SELECT mdblist_checked FROM items WHERE id=3`).Scan(&checkedAt)
	if !checkedAt.Valid {
		t.Fatal("a title MDBList does not know must still be marked checked")
	}
	if c, _, _ := refreshMDBListRatings(10, false); c != 0 {
		t.Fatalf("second run re-checked %d fresh titles", c)
	}
	// Titles missing RT or IMDb are re-checked after a day; the complete show (tt2) waits a week.
	db.Exec(`UPDATE items SET mdblist_checked = datetime('now', '-2 days')`)
	db.Exec(`UPDATE items SET rt_score = 'N/A' WHERE id = 1`)
	paths = nil
	if c, _, _ := refreshMDBListRatings(10, false); c != 3 || strings.Join(paths, ",") != "/imdb/movie/tt1,/imdb/movie/tt404,/imdb/movie/tt4" {
		t.Fatalf("daily re-check: checked=%d paths=%v", c, paths)
	}
}

func TestLibraryFiltersOnMDBListRatings(t *testing.T) {
	setupMDBListTest(t)
	db.Exec(`INSERT INTO items (imdb_id, title, slug, letterboxd, rt_audience, trakt) VALUES
		('tt1', 'High', 'high', '4.3', '90%', '85%'),
		('tt2', 'Low', 'low', '2.9', '40%', '60%'),
		('tt3', 'Unrated', 'unrated', NULL, NULL, NULL)`)
	for _, tc := range []struct{ query, want string }{
		{"lb_min=4", "High"},
		{"rta_max=50", "Low"},
		{"trakt_min=70&lb_min=4", "High"},
	} {
		w := httptest.NewRecorder()
		listItems(w, httptest.NewRequest("GET", "/api/items?"+tc.query, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"title":"`+tc.want+`"`) || strings.Count(w.Body.String(), `"title"`) != 1 {
			t.Fatalf("%s -> %d %s", tc.query, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	listItems(w, httptest.NewRequest("GET", "/api/items?lb_min=6", nil))
	if w.Code != 400 {
		t.Fatalf("Letterboxd above 5 must be rejected, got %d", w.Code)
	}
}
