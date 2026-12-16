package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestFetchMissingPostersOnlyTouchesTitlesWithoutImages(t *testing.T) {
	old := db
	var err error
	db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer func() { db.Close(); db = old }()

	dir := t.TempDir()
	wd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)
	os.Mkdir("posters", 0o755)
	os.WriteFile(filepath.Join("posters", "kept.jpg"), []byte("jpg"), 0o644)

	_, err = db.Exec(`CREATE TABLE items(id INTEGER PRIMARY KEY,imdb_id TEXT,type TEXT,title TEXT,year TEXT,slug TEXT,poster TEXT,poster_sm TEXT);
 INSERT INTO items VALUES(1,'tt1','movie','Empty','2001','empty-2001','',NULL);
 INSERT INTO items VALUES(2,'tt2','movie','NA','2002','na-2002','N/A','N/A');
 INSERT INTO items VALUES(3,'tt3','movie','Upload gone','2003','upload-gone-2003','/posters/gone.jpg',NULL);
 INSERT INTO items VALUES(4,'tt4','movie','Has remote','2004','has-remote-2004','https://image.tmdb.org/t/p/w500/x.jpg',NULL);
 INSERT INTO items VALUES(5,'tt5','movie','Has upload','2005','has-upload-2005','/posters/kept.jpg',NULL);
 INSERT INTO items VALUES(6,'tt6','movie','Nothing found','2006','nothing-found-2006','',NULL);
 INSERT INTO items VALUES(7,NULL,'movie','No IMDb','2007','no-imdb-2007','',NULL);`)
	if err != nil {
		t.Fatal(err)
	}
	asked := map[string]bool{}
	result, err := fetchMissingPosters(func(imdb, typ string) (string, string) {
		asked[imdb] = true
		if imdb == "tt6" {
			return "", ""
		}
		return "new-" + imdb, "small-" + imdb
	})
	if err != nil {
		t.Fatal(err)
	}
	if asked["tt4"] || asked["tt5"] {
		t.Fatalf("titles with images were looked up: %v", asked)
	}
	if result.Missing != 5 || result.Updated != 3 || len(result.Unresolved) != 2 {
		t.Fatalf("unexpected result %+v", result)
	}
	if result.Unresolved[0].Title != "No IMDb" || result.Unresolved[1].Title != "Nothing found" {
		t.Fatalf("unresolved should be sorted titles, got %+v", result.Unresolved)
	}
	for id, want := range map[int]string{1: "new-tt1", 2: "new-tt2", 3: "new-tt3", 4: "https://image.tmdb.org/t/p/w500/x.jpg", 5: "/posters/kept.jpg", 6: ""} {
		var got string
		db.QueryRow("SELECT COALESCE(poster,'') FROM items WHERE id=?", id).Scan(&got)
		if got != want {
			t.Errorf("item %d poster=%q want %q", id, got, want)
		}
	}
}
