package main

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// Searching for titles to add. OMDb matches whole words only and lacks many
// upcoming films, and neither it nor TMDB forgives a typo. So both are asked,
// and when nothing fits well the query is loosened, word by word, and every
// title found is ranked by how closely it resembles what was typed.

// titleHit is one search result, in the shape of OMDb's own.
type titleHit struct {
	Title  string `json:"Title"`
	Year   string `json:"Year"`
	ImdbID string `json:"imdbID"`
	Type   string `json:"Type"`
	Poster string `json:"Poster"`

	original   string  // TMDB's title in the original language
	tmdbPath   string  // "movie/123", to look up the IMDb ID
	direct     bool    // found with the query as typed
	popularity float64 // TMDB's; OMDb has none
	rank       int     // position in the service's own results
	score      float64
}

const (
	strongMatch     = 0.9 // good enough not to loosen the query
	directScore     = 0.75
	knownPopularity = 2  // on TMDB's scale, where most titles are below 1
	maxSearchHits   = 60 // before repeats are dropped
)

var fillerWords = map[string]bool{"the": true, "a": true, "an": true, "of": true, "and": true, "in": true, "to": true}

func searchWords(s string) []string {
	return strings.Fields(strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsMark(r):
			return unicode.ToLower(r)
		case r == '\'', r == '’', r == '‘':
			return -1
		}
		return ' '
	}, s))
}

// keyWords drops filler such as "the", unless that is all there is.
func keyWords(s string) []string {
	words := searchWords(s)
	if key := slices.DeleteFunc(slices.Clone(words), func(w string) bool { return fillerWords[w] }); len(key) > 0 {
		return key
	}
	return words
}

// splitSearchYear takes a trailing year off the query ("dune 1984").
func splitSearchYear(q string) (text, year string) {
	parts := strings.Fields(q)
	if len(parts) > 1 {
		last := strings.Trim(parts[len(parts)-1], "()")
		if n, err := strconv.Atoi(last); err == nil && len(last) == 4 && n >= 1000 && n < 3000 {
			return strings.Join(parts[:len(parts)-1], " "), last
		}
	}
	return strings.Join(parts, " "), ""
}

func editDistance(a, b []rune) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i, ra := range a {
		diagonal := row[0]
		row[0] = i + 1
		for j, rb := range b {
			cost := 1
			if ra == rb {
				cost = 0
			}
			diagonal, row[j+1] = row[j+1], min(diagonal+cost, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(b)]
}

// wordMatch is 1 for the same word, almost that for the start of one (still
// typing, or a missing plural), less for a misspelling and 0 for another word.
func wordMatch(typed, word string) float64 {
	if typed == word {
		return 1
	}
	if len([]rune(typed)) >= 2 && strings.HasPrefix(word, typed) {
		return 0.95
	}
	if s := similarity(typed, word); s >= 0.6 {
		return s
	}
	return 0
}

// similarity is 1 for equal strings, less for each letter that has to change.
func similarity(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	return 1 - float64(editDistance(ra, rb))/float64(max(len(ra), len(rb), 1))
}

// scoreTitle says how much of the query a title covers, 0 to 1. Longer words
// count for more. A year may be the release year or part of the title.
func scoreTitle(query []string, year string, h titleHit) float64 {
	best := 0.0
	for _, title := range []string{h.Title, h.original} {
		words := searchWords(title)
		sum, total := 0.0, 0.0
		for _, q := range query {
			match := 0.0
			for _, w := range words {
				match = max(match, wordMatch(q, w))
			}
			weight := float64(len([]rune(q)))
			sum += match * weight
			total += weight
		}
		if year != "" {
			total += 4
			if strings.HasPrefix(h.Year, year) || slices.Contains(words, year) {
				sum += 4
			}
		}
		best = max(best, sum/total)
		// "spiderman" for "Spider-Man", and the other way round.
		if q, joined := strings.Join(query, ""), strings.Join(words, ""); year == "" && len(q) >= 5 && strings.Contains(joined, q) {
			best = max(best, 0.95)
			if joined == q {
				best = 1
			}
		}
	}
	return best
}

// omdbRefusal tells a bad key or a spent daily limit from "not found"; OMDb
// reports them all the same way.
func omdbRefusal(reason string) error {
	if r := strings.ToLower(reason); strings.Contains(r, "limit") || strings.Contains(r, "key") {
		return errors.New("OMDb: " + reason)
	}
	return nil
}

func searchOMDb(text, year, page string) ([]titleHit, error) {
	var result struct {
		Search []titleHit
		Error  string
	}
	params := map[string]string{"apikey": omdbKey, "s": text, "page": page}
	if year != "" {
		params["y"] = year
	}
	err := omdbFetch(params, &result)
	if err == nil {
		err = omdbRefusal(result.Error)
	}
	for i := range result.Search {
		result.Search[i].rank = i
	}
	return result.Search, err
}

func searchTMDB(mtype, text, year string, page int) ([]titleHit, error) {
	params := url.Values{"query": {text}, "page": {strconv.Itoa(page)}}
	if year != "" {
		params.Set(map[string]string{"movie": "year", "tv": "first_air_date_year"}[mtype], year)
	}
	var result struct {
		Results []struct {
			ID            int64   `json:"id"`
			Title         string  `json:"title"`
			Name          string  `json:"name"`
			OriginalTitle string  `json:"original_title"`
			OriginalName  string  `json:"original_name"`
			ReleaseDate   string  `json:"release_date"`
			FirstAirDate  string  `json:"first_air_date"`
			PosterPath    string  `json:"poster_path"`
			Popularity    float64 `json:"popularity"`
		} `json:"results"`
	}
	if err := tmdbGet("/3/search/"+mtype+"?"+params.Encode(), &result); err != nil {
		return nil, err
	}
	hits := make([]titleHit, 0, len(result.Results))
	for i, r := range result.Results {
		h := titleHit{
			Title: r.Title + r.Name, Type: "movie", Poster: "N/A", popularity: r.Popularity, rank: i,
			original: r.OriginalTitle + r.OriginalName, tmdbPath: fmt.Sprintf("%s/%d", mtype, r.ID),
		}
		if mtype == "tv" {
			h.Type = "series"
		}
		if date := r.ReleaseDate + r.FirstAirDate; len(date) >= 4 {
			h.Year = date[:4]
		}
		if r.PosterPath != "" {
			h.Poster = "https://image.tmdb.org/t/p/w500" + r.PosterPath
		}
		hits = append(hits, h)
	}
	return hits, nil
}

type titleSearch func() ([]titleHit, error)

// searchSlots limits how many requests searches send at once, to stay under TMDB's rate limit.
var searchSlots = make(chan struct{}, 12)

// runSearches runs them at the same time. The error is set only if all failed.
func runSearches(searches []titleSearch) ([]titleHit, error) {
	found := make([][]titleHit, len(searches))
	errs := make([]error, len(searches))
	var wg sync.WaitGroup
	for i, search := range searches {
		wg.Go(func() {
			searchSlots <- struct{}{}
			defer func() { <-searchSlots }()
			found[i], errs[i] = search()
		})
	}
	wg.Wait()
	if slices.Contains(errs, nil) || len(searches) == 0 {
		return slices.Concat(found...), nil
	}
	return nil, errors.Join(errs...)
}

func tmdbSearches(text, year string, pages int) []titleSearch {
	var searches []titleSearch
	for _, mtype := range []string{"movie", "tv"} {
		for page := 1; page <= pages; page++ {
			searches = append(searches, func() ([]titleHit, error) { return searchTMDB(mtype, text, year, page) })
		}
	}
	return searches
}

func omdbSearch(text, year, page string) titleSearch {
	return func() ([]titleHit, error) { return searchOMDb(text, year, page) }
}

// looserSearches finds titles that share only part of the query: each word on
// its own and, for longer queries, all but one. OMDb takes a wildcard, which
// gets past a typo in the latter half of the longest word.
func looserSearches(words []string) []titleSearch {
	words = words[:min(len(words), 6)]
	var searches []titleSearch
	if len(words) > 1 {
		for i, w := range words {
			searches = append(searches, tmdbSearches(w, "", 2)...)
			if len(words) > 2 {
				rest := slices.Delete(slices.Clone(words), i, i+1)
				searches = append(searches, tmdbSearches(strings.Join(rest, " "), "", 1)...)
			}
		}
	}
	longest := []rune(slices.MaxFunc(words, func(a, b string) int { return len([]rune(a)) - len([]rune(b)) }))
	if len(longest) > 3 {
		searches = append(searches, omdbSearch(string(longest[:max(3, len(longest)/2)])+"*", "", "1"))
	}
	return searches
}

// respell replaces each word with the most similar one in the titles found.
func respell(words []string, hits []titleHit) []string {
	fixed := slices.Clone(words)
	for i, typed := range words {
		best := 0.0
		for _, h := range hits {
			for _, w := range searchWords(h.Title) {
				if m := wordMatch(typed, w); m > best {
					best, fixed[i] = m, w
				}
			}
		}
	}
	return fixed
}

func searchTitles(q string) ([]titleHit, error) {
	text, year := splitSearchYear(strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`).Replace(q))
	words := keyWords(text)
	if len(words) == 0 {
		return nil, nil
	}

	// A year can also be part of the name ("Blade Runner 2049"), so try both.
	searches := append(tmdbSearches(text, year, 1), omdbSearch(text, year, "1"))
	if year != "" {
		searches = append(searches, tmdbSearches(text+" "+year, "", 1)...)
		searches = append(searches, omdbSearch(text+" "+year, "", "1"))
	} else {
		searches = append(searches, omdbSearch(text, "", "2"))
	}
	hits, err := runSearches(searches)
	if err != nil {
		return nil, err
	}
	for i := range hits {
		hits[i].direct = true
	}

	// An obscure title can share the misspelling ("Interstelar"), so only a known one settles it.
	matched := func() bool {
		return slices.ContainsFunc(hits, func(h titleHit) bool {
			return h.popularity >= knownPopularity && scoreTitle(words, year, h) >= strongMatch
		})
	}
	if !matched() {
		more, _ := runSearches(looserSearches(words))
		hits = append(hits, more...)
	}
	if !matched() {
		if fixed := respell(words, hits); !slices.Equal(fixed, words) {
			searches := tmdbSearches(strings.Join(fixed, " "), "", 2)
			for i, w := range fixed {
				if len(fixed) > 1 && w != words[i] {
					searches = append(searches, tmdbSearches(w, "", 2)...)
				}
			}
			more, _ := runSearches(searches)
			hits = append(hits, more...)
		}
	}
	return withIMDbIDs(rankTitles(words, year, hits)), nil
}

// rankTitles puts the closest titles first, the most popular first among
// equals, and drops titles that have little to do with the query.
func rankTitles(words []string, year string, hits []titleHit) []titleHit {
	best := 0.0
	for i := range hits {
		hits[i].score = scoreTitle(words, year, hits[i])
		best = max(best, hits[i].score)
	}
	cutoff := max(0.5, best-0.35)
	hits = slices.DeleteFunc(hits, func(h titleHit) bool { return !h.direct && h.score < cutoff })
	query := strings.Join(words, "")
	for i := range hits {
		h := &hits[i]
		if h.direct {
			// TMDB also matches translated titles, which look nothing like the query.
			h.score = max(h.score, directScore)
		}
		// "The Exorcist" before its sequels, also when misspelled.
		if whole := similarity(query, strings.Join(keyWords(h.Title), "")); whole >= 0.8 {
			h.score += whole / 10
		}
	}
	slices.SortStableFunc(hits, func(a, b titleHit) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(b.popularity, a.popularity), cmp.Compare(a.rank, b.rank))
	})
	return hits[:min(len(hits), maxSearchHits)]
}

var tmdbIMDbIDs sync.Map // "movie/123" → "tt…"

func imdbIDOf(tmdbPath string) string {
	if id, ok := tmdbIMDbIDs.Load(tmdbPath); ok {
		return id.(string)
	}
	var ids struct {
		ImdbID string `json:"imdb_id"`
	}
	if tmdbGet("/3/"+tmdbPath+"/external_ids", &ids) != nil || !strings.HasPrefix(ids.ImdbID, "tt") {
		return ""
	}
	tmdbIMDbIDs.Store(tmdbPath, ids.ImdbID)
	return ids.ImdbID
}

// withIMDbIDs fills in the ID the library is keyed by. Titles without one can't be added.
func withIMDbIDs(hits []titleHit) []titleHit {
	var wg sync.WaitGroup
	for i := range hits {
		if hits[i].ImdbID == "" {
			wg.Go(func() {
				searchSlots <- struct{}{}
				defer func() { <-searchSlots }()
				hits[i].ImdbID = imdbIDOf(hits[i].tmdbPath)
			})
		}
	}
	wg.Wait()
	seen := map[string]bool{"": true}
	return slices.DeleteFunc(hits, func(h titleHit) bool {
		repeat := seen[h.ImdbID]
		seen[h.ImdbID] = true
		return repeat
	})
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	hits, err := searchTitles(r.URL.Query().Get("q"))
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "Could not reach OMDb or TMDB")
		return
	}
	if hits == nil {
		hits = []titleHit{}
	}
	jsonResp(w, map[string]any{"Search": hits, "Response": "True"})
}

// ── Details ──────────────────────────────────────────────────────────────────

var errTitleNotFound = errors.New("title not found")

// titleData returns a title's details under OMDb's field names, with what OMDb
// doesn't know yet, such as an upcoming film's final title and poster, from TMDB.
func titleData(imdbID, title, year string) (map[string]any, error) {
	data, err := omdbGet(imdbID, title, year)
	known := err == nil && str(data["Response"]) == "True"
	if err == nil && !known {
		// Not the same as an unknown title: saving TMDB's details now would leave out the ratings for good.
		err = omdbRefusal(str(data["Error"]))
	}
	if err != nil {
		return nil, err
	}
	missing := func(key string) bool { return str(data[key]) == "" || str(data[key]) == "N/A" }
	if known {
		if !missing("Plot") && !missing("Poster") && !missing("imdbRating") {
			return data, nil
		}
		imdbID = str(data["imdbID"])
	}
	extra := tmdbTitleData(imdbID)
	if !known {
		if extra == nil {
			return nil, errTitleNotFound
		}
		return extra, nil
	}
	// Until release OMDb can keep a working title ("Untitled Mike Flanagan Project") and an old date.
	if missing("imdbRating") && str(data["Type"]) == "movie" && str(extra["Year"]) != "" {
		data["Title"], data["Year"] = extra["Title"], extra["Year"]
	}
	for key, value := range extra {
		if missing(key) {
			data[key] = value
		}
	}
	return data, nil
}

func tmdbTitleData(imdbID string) map[string]any {
	if !strings.HasPrefix(imdbID, "tt") {
		return nil
	}
	type result struct {
		ID int64 `json:"id"`
	}
	var found struct {
		Movies []result `json:"movie_results"`
		Series []result `json:"tv_results"`
	}
	if err := tmdbGet("/3/find/"+url.PathEscape(imdbID)+"?external_source=imdb_id", &found); err != nil {
		return nil
	}
	path, kind := "", "movie"
	if len(found.Movies) > 0 {
		path = fmt.Sprintf("movie/%d", found.Movies[0].ID)
	} else if len(found.Series) > 0 {
		path, kind = fmt.Sprintf("tv/%d", found.Series[0].ID), "series"
	} else {
		return nil
	}
	var detail map[string]any
	if err := tmdbGet("/3/"+path+"?language=en-US&append_to_response=credits", &detail); err != nil {
		return nil
	}

	list := func(key, field string) string {
		var names []string
		values, _ := detail[key].([]any)
		for _, v := range values {
			if m, ok := v.(map[string]any); ok && str(m[field]) != "" {
				names = append(names, str(m[field]))
			}
		}
		return strings.Join(names, ", ")
	}
	people := func(credits []CreditPerson) string {
		names := make([]string, len(credits))
		for i, p := range credits {
			names[i] = p.Name
		}
		return strings.Join(names, ", ")
	}
	directors, cast := previewCredits(detail)
	data := map[string]any{
		"Response": "True", "imdbID": imdbID, "Type": kind,
		"Title": str(detail["title"]) + str(detail["name"]), "Plot": str(detail["overview"]),
		"Genre": list("genres", "name"), "Language": list("spoken_languages", "english_name"), "Country": list("production_countries", "name"),
		"Director": people(directors), "Actors": people(cast), "Year": "",
	}
	if date := str(detail["release_date"]) + str(detail["first_air_date"]); len(date) >= 4 {
		data["Year"] = date[:4]
	}
	if poster := str(detail["poster_path"]); poster != "" {
		data["Poster"] = "https://image.tmdb.org/t/p/w500" + poster
	}
	if minutes, _ := detail["runtime"].(float64); minutes > 0 {
		data["Runtime"] = fmt.Sprintf("%.0f min", minutes)
	}
	if seasons, _ := detail["number_of_seasons"].(float64); seasons > 0 {
		data["totalSeasons"] = fmt.Sprintf("%.0f", seasons)
	}
	for _, key := range []string{"Plot", "Genre", "Language", "Country", "Director", "Actors", "Poster", "Runtime", "imdbRating", "imdbVotes", "Metascore"} {
		if str(data[key]) == "" {
			data[key] = "N/A"
		}
	}
	return data
}
