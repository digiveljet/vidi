package main

import (
	"database/sql"
	"testing"
)

func TestAuditRepairsBrokenURLsNotOnlyEmptyFields(t *testing.T) {
	old := db
	var err error
	db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer func() { db.Close(); db = old }()
	_, err = db.Exec(`CREATE TABLE items(id INTEGER PRIMARY KEY,imdb_id TEXT,type TEXT,title TEXT,poster TEXT,poster_sm TEXT);
 INSERT INTO items VALUES(1,'tt1','movie','Broken URL','https://old/404',NULL);
 INSERT INTO items VALUES(2,'tt2','movie','Missing','N/A',NULL);
 INSERT INTO items VALUES(3,'tt3','movie','Custom','/posters/custom.jpg',NULL);
 INSERT INTO items VALUES(4,'tt4','movie','No replacement','https://old/404',NULL);
 INSERT INTO items VALUES(5,'tt5','movie','Broken thumbnail','healthy','https://old/404');`)
	if err != nil {
		t.Fatal(err)
	}
	health := func(u string) bool {
		return u == "healthy" || u == "/posters/custom.jpg" || u == "new" || u == "new-small"
	}
	result, err := auditPosters(health, func(id, typ string) (string, string) {
		if id == "tt3" {
			t.Error("healthy custom artwork should not be replaced")
		}
		if id == "tt4" {
			return "", ""
		}
		return "new", "new-small"
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Checked != 5 || result.Updated != 3 || result.Unresolved != 1 {
		t.Fatalf("unexpected counts %+v", result)
	}
	for _, tc := range []struct {
		id   int
		want string
	}{{1, "new"}, {2, "new"}, {3, "/posters/custom.jpg"}, {4, "https://old/404"}, {5, "new"}} {
		var got string
		if err := db.QueryRow("SELECT poster FROM items WHERE id=?", tc.id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Errorf("item %d poster=%q want %q", tc.id, got, tc.want)
		}
	}
}
