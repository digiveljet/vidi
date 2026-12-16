package main

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestLibraryRatingFilters(t *testing.T) {
	previous := db
	var err error
	db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close(); db = previous })
	initDB()
	fixtures := []struct {
		title       string
		imdb, rt    any
		typ, status string
		next        int
	}{
		{"Alpha", "7.0", "70%", "movie", "want_to_watch", 1},
		{"Bravo", "8.0", "90%", "movie", "watched", 1},
		{"Charlie", "9.0", "100%", "series", "want_to_watch", 0},
		{"Delta", "0", "0%", "movie", "want_to_watch", 0},
		{"Echo", "10", " 80 % ", "movie", "want_to_watch", 1},
		{"Foxtrot", "6.5", "85", "movie", "want_to_watch", 1},
		{"Missing", nil, nil, "movie", "want_to_watch", 1},
		{"Empty", "", "", "movie", "want_to_watch", 1},
		{"Unknown", "N/A", "N/A", "movie", "want_to_watch", 1},
		{"Malformed", "7junk", "90%junk", "movie", "want_to_watch", 1},
		{"Outside", "11", "101%", "movie", "want_to_watch", 1},
		{"Only IMDb", "8.0", "N/A", "movie", "want_to_watch", 1},
		{"Only RT", "N/A", "90%", "movie", "want_to_watch", 1},
	}
	for _, f := range fixtures {
		_, err := db.Exec(`INSERT INTO items(title,imdb_rating,rt_score,type,status,watch_next,providers_fi) VALUES(?,?,?,?,?,?,?)`, f.title, f.imdb, f.rt, f.typ, f.status, f.next, `{"v":3,"raw":{"FI":{"flatrate":[{"provider_name":"fixture"}]},"US":{"rent":[{"provider_name":"fixture"}]}}}`)
		if err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name, query string
		want        []string
	}{
		{"IMDb inclusive", "imdb_min=7&imdb_max=9", []string{"Alpha", "Bravo", "Charlie", "Only IMDb"}},
		{"IMDb min only", "imdb_min=9", []string{"Charlie", "Echo"}},
		{"IMDb max only", "imdb_max=0", []string{"Delta"}},
		{"RT inclusive percentages", "rt_min=70&rt_max=90", []string{"Alpha", "Bravo", "Echo", "Foxtrot", "Only RT"}},
		{"RT min only", "rt_min=90", []string{"Bravo", "Charlie", "Only RT"}},
		{"RT max only", "rt_max=0", []string{"Delta"}},
		{"zero is not unknown", "imdb_min=0&rt_min=0", []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot"}},
		{"IMDb reversed", "imdb_min=9&imdb_max=7", []string{"Alpha", "Bravo", "Charlie", "Only IMDb"}},
		{"RT reversed", "rt_min=90&rt_max=70", []string{"Alpha", "Bravo", "Echo", "Foxtrot", "Only RT"}},
		{"exact bounds", "imdb_min=8&imdb_max=8&rt_min=90&rt_max=90", []string{"Bravo"}},
		{"combined", "imdb_min=7&rt_min=80&type=movie&status=watched,want_to_watch&watch_next=1&streaming=1&vpn=1&q=Brav", []string{"Bravo"}},
		{"type intersection", "imdb_min=7&rt_min=80&type=series&status=want_to_watch", []string{"Charlie"}},
		{"no matches", "imdb_max=6&rt_min=80", []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handleItems(rec, httptest.NewRequest("GET", "/api/items?sort=title&order=asc&"+tc.query, nil))
			if rec.Code != 200 {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			var rows []struct {
				Title string `json:"title"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
				t.Fatal(err)
			}
			titles := make([]string, 0, len(rows))
			for _, row := range rows {
				titles = append(titles, row.Title)
			}
			if !reflect.DeepEqual(titles, tc.want) {
				t.Fatalf("got %v, want %v", titles, tc.want)
			}
		})
	}
	for _, query := range []string{"", "imdb_min=&imdb_max=&rt_min=&rt_max="} {
		rec := httptest.NewRecorder()
		handleItems(rec, httptest.NewRequest("GET", "/api/items?"+query, nil))
		var rows []any
		if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
			t.Fatal(err)
		}
		if rec.Code != 200 || len(rows) != len(fixtures) {
			t.Fatalf("blank bounds filtered rows: %d %s", rec.Code, rec.Body.String())
		}
	}
	for _, query := range []string{"imdb_min=-1", "imdb_max=10.1", "rt_min=-1", "rt_max=101", "imdb_min=NaN", "rt_max=Inf", "rt_min=90%25", "imdb_min=abc", "imdb_max=7junk", "rt_min=1e2", "rt_min=0x10", "imdb_min=7%20OR%201=1", "imdb_min=7&imdb_min=8"} {
		t.Run("invalid "+query, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handleItems(rec, httptest.NewRequest("GET", "/api/items?"+query, nil))
			if rec.Code != 400 {
				t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestExtractRottenTomatoesCriticScore(t *testing.T) {
	data := map[string]any{"Ratings": []any{map[string]any{"Source": "Internet Movie Database", "Value": "8.4/10"}, map[string]any{"Source": "Rotten Tomatoes", "Value": "92%"}}}
	if got := extractRT(data); got != "92%" {
		t.Fatalf("wrong source: %s", got)
	}
}
