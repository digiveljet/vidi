package main

import "testing"

func TestPersonSlug(t *testing.T) {
	cases := map[string]string{
		"Denis Villeneuve":  "137427-denis-villeneuve",
		"Gaspar Noé":        "137427-gaspar-noé",
		"  ":                "137427",
		"Robert Downey Jr.": "137427-robert-downey-jr",
	}
	for name, want := range cases {
		if got := personSlug(137427, name); got != want {
			t.Errorf("personSlug(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestLeadingPersonID(t *testing.T) {
	for key, want := range map[string]string{"137427-denis-villeneuve": "137427", "137427": "137427"} {
		if m := leadingPersonID.FindStringSubmatch(key); m == nil || m[1] != want {
			t.Errorf("%q: got %v", key, m)
		}
	}
	if leadingPersonID.FindStringSubmatch("denis-villeneuve") != nil {
		t.Error("name slug must not parse as an id")
	}
}

func TestBuildPersonCredits(t *testing.T) {
	cast := []tmdbPersonCredit{
		{ID: 1, MediaType: "movie", Title: "Dune", ReleaseDate: "2021-09-15", PosterPath: "/d.jpg", VoteCount: 900, Character: "Cameo"},
		{ID: 2, MediaType: "tv", Name: "Late Show", FirstAirDate: "2015-01-01", PosterPath: "/l.jpg", VoteCount: 50, GenreIDs: []int{10767}, Character: "Guest"},
		{ID: 3, MediaType: "movie", Title: "Making Of", ReleaseDate: "2020-01-01", PosterPath: "/m.jpg", VoteCount: 20, Character: "Himself"},
		{ID: 4, MediaType: "movie", Title: "Obscure", VoteCount: 1},
	}
	crew := []tmdbPersonCredit{
		{ID: 1, MediaType: "movie", Title: "Dune", ReleaseDate: "2021-09-15", PosterPath: "/d.jpg", VoteCount: 900, Job: "Director"},
		{ID: 1, MediaType: "movie", Title: "Dune", ReleaseDate: "2021-09-15", PosterPath: "/d.jpg", VoteCount: 900, Job: "Screenplay"},
		{ID: 1, MediaType: "movie", Title: "Dune", ReleaseDate: "2021-09-15", PosterPath: "/d.jpg", VoteCount: 900, Job: "Director"},
		{ID: 5, MediaType: "movie", Title: "Dune: Part Three", PosterPath: "/d3.jpg", VoteCount: 0, Job: "Director"},
		{ID: 6, MediaType: "movie", Title: "Arrival", ReleaseDate: "2016-11-10", PosterPath: "/a.jpg", VoteCount: 800, Job: "Producer"},
	}
	got := buildPersonCredits(cast, crew)
	if len(got) != 2 {
		t.Fatalf("got %d credits: %+v", len(got), got)
	}
	if got[0].TmdbID != 5 || !got[0].Directed {
		t.Errorf("undated announced title should come first: %+v", got[0])
	}
	d := got[1]
	if d.TmdbID != 1 || !d.Directed || !d.Wrote || !d.Acted || d.Character != "Cameo" || len(d.Jobs) != 2 || d.Year != "2021" {
		t.Errorf("merged credit wrong: %+v", d)
	}
}
