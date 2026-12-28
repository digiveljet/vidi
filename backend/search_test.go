package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// fakeCatalogue answers like the real services: whole words only, no typos
// forgiven. OMDb lacks the upcoming film and takes a trailing wildcard.
type fakeCatalogue struct {
	down         bool
	omdbError    string
	limited      int
	workingTitle bool
}

type fakeTitle struct {
	id                      int
	title, alias, year, typ string
	omdb                    bool
}

var fakeTitles = []fakeTitle{
	{1, "The Exorcist: Martyrs", "", "2027", "movie", false},
	{2, "The Exorcist", "", "1973", "movie", true},
	{3, "The Exorcist: Believer", "", "2023", "movie", true},
	{4, "Martyrs", "", "2008", "movie", true},
	{5, "Blade Runner 2049", "", "2017", "movie", true},
	{6, "Dune", "", "1984", "movie", true},
	{7, "Dune", "", "2021", "movie", true},
	{8, "The Fellowship of the Ring", "Taru sormusten herrasta", "2001", "movie", false},
	{9, "Ocean's Eleven", "", "2001", "movie", true},
	{11, "Spider-Man", "Spiderman", "2002", "movie", false},
	{13, "Interstelar", "", "2014", "movie", false},
	{14, "Interstellar", "", "2014", "movie", true},
	{12, "Spiderman Fan Film", "", "2020", "movie", false},
	{10, "Exorcism Tapes", "", "2011", "movie", true},
}

func (t fakeTitle) popularity() float64 {
	if t.title == "Interstelar" {
		return 0.1
	}
	return 10
}

func (f *fakeCatalogue) RoundTrip(r *http.Request) (*http.Response, error) {
	if f.down {
		return nil, io.ErrUnexpectedEOF
	}
	if f.limited > 0 && r.URL.Host != "www.omdbapi.com" {
		f.limited--
		return &http.Response{StatusCode: 429, Body: http.NoBody}, nil
	}
	q, path, body := r.URL.Query(), r.URL.Path, any(map[string]any{"Response": "False", "Error": f.omdbError})
	hasAll := func(t fakeTitle, query string) bool {
		words := searchWords(t.title + " " + t.alias)
		for _, w := range strings.Fields(strings.ToLower(query)) {
			if prefix, ok := strings.CutSuffix(w, "*"); ok {
				if !slices.ContainsFunc(words, func(x string) bool { return strings.HasPrefix(x, prefix) }) {
					return false
				}
			} else if !slices.Contains(words, strings.Join(searchWords(w), "")) {
				return false
			}
		}
		return true
	}
	switch {
	case q.Get("i") == "tt1" && f.workingTitle:
		body = map[string]any{"Response": "True", "imdbID": "tt1", "Title": "Untitled Exorcist Project", "Year": "2026", "Type": "movie", "Poster": "N/A", "Plot": "OMDb's plot.", "imdbRating": "N/A"}
	case r.URL.Host == "www.omdbapi.com" && q.Get("s") != "":
		found := []any{}
		for _, t := range fakeTitles {
			if t.omdb && q.Get("page") == "1" && hasAll(t, q.Get("s")) && (q.Get("y") == "" || q.Get("y") == t.year) {
				found = append(found, map[string]any{"Title": t.title, "Year": t.year, "imdbID": fmt.Sprintf("tt%d", t.id), "Type": t.typ, "Poster": "N/A"})
			}
		}
		body = map[string]any{"Search": found, "Response": "True"}
	case strings.HasPrefix(path, "/3/search/"):
		found := []any{}
		for _, t := range fakeTitles {
			if path == "/3/search/"+t.typ && q.Get("page") == "1" && hasAll(t, q.Get("query")) && (q.Get("year") == "" || q.Get("year") == t.year) {
				found = append(found, map[string]any{"id": t.id, "title": t.title, "release_date": t.year + "-03-12", "popularity": t.popularity()})
			}
		}
		body = map[string]any{"results": found}
	case strings.HasSuffix(path, "/external_ids"):
		body = map[string]any{"imdb_id": "tt" + strings.Split(path, "/")[3]}
	case path == "/3/find/tt1":
		body = map[string]any{"movie_results": []any{map[string]any{"id": 1, "release_date": "2027-03-12"}}}
	case path == "/3/movie/1":
		body = map[string]any{"title": "The Exorcist: Martyrs", "release_date": "2027-03-12", "overview": "A new story.", "poster_path": "/m.jpg",
			"genres": []any{map[string]any{"name": "Horror"}}, "credits": map[string]any{"crew": []any{map[string]any{"name": "Mike Flanagan", "job": "Director"}}}}
	}
	b, _ := json.Marshal(body)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(b))), Header: http.Header{}}, nil
}

func useFakeCatalogue(t *testing.T) *fakeCatalogue {
	f := &fakeCatalogue{}
	oldOMDb, oldTMDB := omdbClient, tmdbClient
	omdbClient, tmdbClient = &http.Client{Transport: f}, &http.Client{Transport: f}
	tmdbIMDbIDs.Clear()
	t.Cleanup(func() { omdbClient, tmdbClient = oldOMDb, oldTMDB })
	return f
}

func TestSearchFindsTitlesDespiteTypos(t *testing.T) {
	useFakeCatalogue(t)
	for query, want := range map[string]string{
		"The Exorcist: Martyrs":    "The Exorcist: Martyrs",
		"  the exorcist  martyrs ": "The Exorcist: Martyrs",
		"exorcist martyr":          "The Exorcist: Martyrs",
		"exorcist marchers":        "The Exorcist: Martyrs",
		"exorsist martyrs":         "The Exorcist: Martyrs",
		"exorsist marters":         "The Exorcist: Martyrs",
		"exorcist martyrs 2027":    "The Exorcist: Martyrs",
		"exorsist":                 "The Exorcist",
		"martyrs":                  "Martyrs",
		"blade runner 2049":        "Blade Runner 2049",
		"blade runer":              "Blade Runner 2049",
		"spiderman":                "Spider-Man",
		"dune 1984":                "Dune",
		"ocean’s eleven":           "Ocean's Eleven",
		"taru sormusten herrasta":  "The Fellowship of the Ring",
		"felowship of the ring":    "The Fellowship of the Ring",
	} {
		hits, err := searchTitles(query)
		if err != nil || len(hits) == 0 || hits[0].Title != want {
			t.Errorf("%q: first of %+v, %v; want %q", query, hits, err, want)
		}
	}

	if hits, _ := searchTitles("dune 1984"); hits[0].Year != "1984" {
		t.Errorf("the year must decide: %+v", hits)
	}
	hits, _ := searchTitles("dune")
	if len(hits) != 2 || hits[0].ImdbID == hits[1].ImdbID {
		t.Errorf("want each Dune once: %+v", hits)
	}
	if hits, _ := searchTitles("interstelar"); !slices.ContainsFunc(hits, func(h titleHit) bool { return h.Title == "Interstellar" }) {
		t.Errorf("an obscure title with the same misspelling must not hide the known one: %+v", hits)
	}
	if hits, _ := searchTitles("zzqqxx"); len(hits) != 0 {
		t.Errorf("nonsense must find nothing: %+v", hits)
	}
}

func TestSearchReportsWhenBothServicesFail(t *testing.T) {
	useFakeCatalogue(t).down = true
	w := httptest.NewRecorder()
	handleSearch(w, httptest.NewRequest("GET", "/api/search?q=dune", nil))
	if w.Code != 502 {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestTitleOnlyTMDBKnowsCanBePreviewed(t *testing.T) {
	useFakeCatalogue(t)
	data, err := titleData("tt1", "", "")
	if err != nil || data["Title"] != "The Exorcist: Martyrs" || data["Year"] != "2027" || data["Director"] != "Mike Flanagan" ||
		data["Genre"] != "Horror" || data["Poster"] != "https://image.tmdb.org/t/p/w500/m.jpg" || data["Runtime"] != "N/A" {
		t.Fatalf("%+v, %v", data, err)
	}
	if _, err := titleData("tt404", "", ""); err != errTitleNotFound {
		t.Fatalf("err = %v", err)
	}
}

func TestOMDbLimitIsNotAnUnknownTitle(t *testing.T) {
	useFakeCatalogue(t).omdbError = "Request limit reached!"
	if data, err := titleData("tt1", "", ""); err == nil || err == errTitleNotFound {
		t.Fatalf("a title must not be saved without its ratings: %+v, %v", data, err)
	}
}

func TestTMDBRateLimitIsRetried(t *testing.T) {
	useFakeCatalogue(t).limited = 1
	if id := imdbIDOf("movie/1"); id != "tt1" {
		t.Fatalf("id = %q", id)
	}
}

func TestFinalTitleReplacesOMDbWorkingTitle(t *testing.T) {
	useFakeCatalogue(t).workingTitle = true
	data, err := titleData("tt1", "", "")
	if err != nil || data["Title"] != "The Exorcist: Martyrs" || data["Year"] != "2027" || data["Plot"] != "OMDb's plot." {
		t.Fatalf("%+v, %v", data, err)
	}
}
