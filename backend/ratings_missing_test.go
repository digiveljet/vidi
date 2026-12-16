package main

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"
)

func TestFetchMissingRatings(t *testing.T) {
	setupMDBListTest(t)
	db.Exec(`INSERT INTO items (id, imdb_id, type, title, slug, imdb_rating, rt_score) VALUES
		(1, 'tt1', 'movie', 'Complete', 'complete', '7.0', '80%'),
		(2, 'tt2', 'movie', 'Gets both', 'gets-both', 'N/A', 'N/A'),
		(3, 'tt3', 'movie', 'Unreleased', 'unreleased', 'N/A', NULL),
		(4, 'tt4', 'series', 'Broken', 'broken', '6.0', ''),
		(5, '', 'movie', 'No IMDb id', 'no-imdb', NULL, NULL)`)

	w := httptest.NewRecorder()
	handleMissingRatings(w, httptest.NewRequest("GET", "/api/metadata/ratings/missing", nil))
	var listed struct {
		Missing int                  `json:"missing"`
		Titles  []missingRatingTitle `json:"titles"`
	}
	json.Unmarshal(w.Body.Bytes(), &listed)
	if listed.Missing != 4 || listed.Titles[0].Title != "Broken" || len(listed.Titles[0].Missing) != 1 || listed.Titles[0].Missing[0] != "RT" {
		t.Fatalf("GET = %s", w.Body.String())
	}

	var calls []string
	result, err := fetchMissingRatings(func(imdbID, itemType string) (mdblistRatings, error) {
		calls = append(calls, imdbID+"/"+itemType)
		switch imdbID {
		case "tt2":
			return mdblistRatings{IMDb: "6.7", RT: "43%"}, nil
		case "tt4":
			return mdblistRatings{}, errors.New("HTTP 500")
		}
		return mdblistRatings{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 3 {
		t.Fatalf("complete titles and titles without an IMDb id must not be fetched: %v", calls)
	}
	if result.Missing != 4 || result.Updated != 1 || result.Failed != 1 || len(result.Unresolved) != 3 {
		t.Fatalf("result = %+v", result)
	}
	var imdb, rt string
	db.QueryRow(`SELECT imdb_rating, rt_score FROM items WHERE id=2`).Scan(&imdb, &rt)
	if imdb != "6.7" || rt != "43%" {
		t.Fatalf("item 2 = %s %s", imdb, rt)
	}

	mdblistKey = ""
	w = httptest.NewRecorder()
	handleMissingRatings(w, httptest.NewRequest("POST", "/api/metadata/ratings/missing", nil))
	if w.Code != 503 {
		t.Fatalf("POST without a key = %d", w.Code)
	}
}
