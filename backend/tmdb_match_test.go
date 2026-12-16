package main

import "testing"

func TestPickTMDBMatch(t *testing.T) {
	cands := []tmdbCandidate{
		{ID: 1, Title: "Under the Skin", Date: "2014-03-14"},
		{ID: 2, Title: "Under the Skin", Date: "1997-09-01"},
		{ID: 3, Title: "Ghostbusters II", Date: "1989-06-16"},
	}
	cases := []struct {
		title, year string
		want        int64
	}{
		{"Under the Skin", "2013", 1},
		{"under the skin (2014)", "2014", 1},
		{"Under the Skin", "2005", 0},
		{"Ghostbusters II", "1989", 3},
		{"Ghostbusters 2", "1989", 0},
		{"", "2014", 0},
		{"Under the Skin", "", 0},
	}
	for _, c := range cases {
		if got := pickTMDBMatch(c.title, c.year, cands); got != c.want {
			t.Errorf("pickTMDBMatch(%q,%q) = %d, want %d", c.title, c.year, got, c.want)
		}
	}
	dup := []tmdbCandidate{{ID: 1, Title: "Talk to Me", Date: "2023-01-01"}, {ID: 2, Title: "Talk to Me", Date: "2024-01-01"}}
	if got := pickTMDBMatch("Talk to Me", "2023", dup); got != 0 {
		t.Errorf("ambiguous match should be 0, got %d", got)
	}
}
