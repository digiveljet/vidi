package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Person pages: /api/person/{id}[-name-slug], or /api/person?name=Full Name when
// only the credited name is known (OMDb director/actor strings).

type PersonCredit struct {
	TmdbID         int64    `json:"tmdb_id"`
	MediaType      string   `json:"media_type"`
	Title          string   `json:"title"`
	Year           string   `json:"year"`
	Poster         string   `json:"poster"`
	Rating         float64  `json:"rating"`
	VoteCount      float64  `json:"vote_count"`
	Character      string   `json:"character,omitempty"`
	Jobs           []string `json:"jobs"`
	Directed       bool     `json:"directed"`
	Acted          bool     `json:"acted"`
	Wrote          bool     `json:"wrote"`
	InLibrary      bool     `json:"in_library"`
	LibrarySlug    string   `json:"library_slug,omitempty"`
	Status         string   `json:"status,omitempty"`
	PersonalRating int64    `json:"personal_rating,omitempty"`
}

type Person struct {
	ID           int64          `json:"id"`
	Slug         string         `json:"slug"`
	Name         string         `json:"name"`
	Profile      string         `json:"profile"`
	Biography    string         `json:"biography"`
	Birthday     string         `json:"birthday"`
	Deathday     string         `json:"deathday"`
	PlaceOfBirth string         `json:"place_of_birth"`
	KnownFor     string         `json:"known_for"`
	ImdbID       string         `json:"imdb_id"`
	Credits      []PersonCredit `json:"credits"`
}

type cachedPerson struct {
	at     time.Time
	person Person
}

var personCache sync.Map // tmdb person id -> cachedPerson (TMDB part only)

const personCacheTTL = 6 * time.Hour

var leadingPersonID = regexp.MustCompile(`^(\d+)(?:-|$)`)

func personSlug(id int64, name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return strconv.FormatInt(id, 10)
	}
	return fmt.Sprintf("%d-%s", id, s)
}

// findPersonByName picks the TMDB person for a credited name: an exact
// (case/punctuation-insensitive) name match wins, most popular first.
func findPersonByName(name string) (int64, error) {
	var res struct {
		Results []struct {
			ID         int64   `json:"id"`
			Name       string  `json:"name"`
			Popularity float64 `json:"popularity"`
		} `json:"results"`
	}
	if err := tmdbGet("/3/search/person?query="+url.QueryEscape(name)+"&language=en-US&page=1", &res); err != nil {
		return 0, err
	}
	want := normalizeTitle(name)
	var best int64
	bestPop := -1.0
	for _, p := range res.Results {
		if normalizeTitle(p.Name) == want && p.Popularity > bestPop {
			best, bestPop = p.ID, p.Popularity
		}
	}
	if best == 0 && len(res.Results) > 0 {
		best = res.Results[0].ID
	}
	return best, nil
}

// Talk, news and reality appearances are noise on a filmography.
var personNoiseGenres = map[int]bool{10763: true, 10764: true, 10767: true}

func isSelfRole(character string) bool {
	c := strings.ToLower(strings.TrimSpace(character))
	return c == "self" || c == "himself" || c == "herself" || c == "themselves" ||
		strings.HasPrefix(c, "self ") || strings.HasPrefix(c, "self -") || strings.HasPrefix(c, "himself ") || strings.HasPrefix(c, "herself ")
}

type tmdbPersonCredit struct {
	ID           int64   `json:"id"`
	MediaType    string  `json:"media_type"`
	Title        string  `json:"title"`
	Name         string  `json:"name"`
	ReleaseDate  string  `json:"release_date"`
	FirstAirDate string  `json:"first_air_date"`
	PosterPath   string  `json:"poster_path"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    float64 `json:"vote_count"`
	GenreIDs     []int   `json:"genre_ids"`
	Character    string  `json:"character"`
	Job          string  `json:"job"`
}

func buildPersonCredits(cast, crew []tmdbPersonCredit) []PersonCredit {
	byKey := map[string]*PersonCredit{}
	var order []string
	get := func(c tmdbPersonCredit) *PersonCredit {
		if c.ID == 0 || (c.MediaType != "movie" && c.MediaType != "tv") {
			return nil
		}
		for _, g := range c.GenreIDs {
			if personNoiseGenres[g] {
				return nil
			}
		}
		key := fmt.Sprintf("%s-%d", c.MediaType, c.ID)
		if pc, ok := byKey[key]; ok {
			return pc
		}
		title, date := c.Title, c.ReleaseDate
		if c.MediaType == "tv" {
			title, date = c.Name, c.FirstAirDate
		}
		year := ""
		if len(date) >= 4 {
			year = date[:4]
		}
		poster := ""
		if c.PosterPath != "" {
			poster = "https://image.tmdb.org/t/p/w342" + c.PosterPath
		}
		pc := &PersonCredit{TmdbID: c.ID, MediaType: c.MediaType, Title: title, Year: year, Poster: poster,
			Rating: c.VoteAverage, VoteCount: c.VoteCount, Jobs: []string{}}
		byKey[key] = pc
		order = append(order, key)
		return pc
	}
	for _, c := range cast {
		if isSelfRole(c.Character) {
			continue
		}
		if pc := get(c); pc != nil {
			pc.Acted = true
			if pc.Character == "" {
				pc.Character = c.Character
			}
		}
	}
	for _, c := range crew {
		job := c.Job
		var directed, wrote bool
		switch job {
		case "Director", "Creator", "Co-Director":
			directed = true
		case "Screenplay", "Writer", "Story", "Novel", "Author", "Teleplay":
			wrote = true
		default:
			continue
		}
		pc := get(c)
		if pc == nil {
			continue
		}
		pc.Directed = pc.Directed || directed
		pc.Wrote = pc.Wrote || wrote
		dup := false
		for _, j := range pc.Jobs {
			if j == job {
				dup = true
			}
		}
		if !dup {
			pc.Jobs = append(pc.Jobs, job)
		}
	}
	out := make([]PersonCredit, 0, len(order))
	for _, k := range order {
		pc := byKey[k]
		if pc.VoteCount < 5 && pc.Poster == "" {
			continue
		}
		out = append(out, *pc)
	}
	// Announced titles without a date first, then newest first, then most voted.
	sort.SliceStable(out, func(i, j int) bool {
		yi, yj := out[i].Year, out[j].Year
		if (yi == "") != (yj == "") {
			return yi == ""
		}
		if yi != yj {
			return yi > yj
		}
		return out[i].VoteCount > out[j].VoteCount
	})
	return out
}

func fetchPerson(id int64) (Person, error) {
	if v, ok := personCache.Load(id); ok {
		if c := v.(cachedPerson); time.Since(c.at) < personCacheTTL {
			return c.person, nil
		}
	}
	var d struct {
		ID           int64  `json:"id"`
		Name         string `json:"name"`
		ProfilePath  string `json:"profile_path"`
		Biography    string `json:"biography"`
		Birthday     string `json:"birthday"`
		Deathday     string `json:"deathday"`
		PlaceOfBirth string `json:"place_of_birth"`
		KnownFor     string `json:"known_for_department"`
		ImdbID       string `json:"imdb_id"`
		Credits      struct {
			Cast []tmdbPersonCredit `json:"cast"`
			Crew []tmdbPersonCredit `json:"crew"`
		} `json:"combined_credits"`
	}
	if err := tmdbGet(fmt.Sprintf("/3/person/%d?language=en-US&append_to_response=combined_credits", id), &d); err != nil {
		return Person{}, err
	}
	if d.ID == 0 {
		return Person{}, fmt.Errorf("person %d not found", id)
	}
	p := Person{ID: d.ID, Slug: personSlug(d.ID, d.Name), Name: d.Name, Biography: strings.TrimSpace(d.Biography),
		Birthday: d.Birthday, Deathday: d.Deathday, PlaceOfBirth: d.PlaceOfBirth, KnownFor: d.KnownFor, ImdbID: d.ImdbID,
		Credits: buildPersonCredits(d.Credits.Cast, d.Credits.Crew)}
	if d.ProfilePath != "" {
		p.Profile = "https://image.tmdb.org/t/p/h632" + d.ProfilePath
	}
	personCache.Store(id, cachedPerson{time.Now(), p})
	return p, nil
}

// markLibraryCredits flags credits already in the library (matched on TMDB ID).
func markLibraryCredits(credits []PersonCredit) []PersonCredit {
	out := make([]PersonCredit, len(credits))
	copy(out, credits)
	rows, err := db.Query(`SELECT tmdb_id, COALESCE(type,''), COALESCE(slug,''), COALESCE(status,''), personal_rating FROM items WHERE tmdb_id > 0`)
	if err != nil {
		return out
	}
	defer rows.Close()
	type lib struct {
		slug, status string
		rating       int64
	}
	library := map[string]lib{}
	for rows.Next() {
		var id int64
		var typ, slug, status string
		var rating sql.NullInt64
		if rows.Scan(&id, &typ, &slug, &status, &rating) == nil {
			mt := "movie"
			if typ == "series" {
				mt = "tv"
			}
			library[fmt.Sprintf("%s-%d", mt, id)] = lib{slug, status, rating.Int64}
		}
	}
	for i := range out {
		if l, ok := library[fmt.Sprintf("%s-%d", out[i].MediaType, out[i].TmdbID)]; ok {
			out[i].InLibrary, out[i].LibrarySlug, out[i].Status, out[i].PersonalRating = true, l.slug, l.status, l.rating
		}
	}
	return out
}

func handlePerson(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		jsonErr(w, 405, "GET required")
		return
	}
	key := strings.Trim(strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/api/person"), "/"), "/")
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	var id int64
	switch {
	case key != "":
		m := leadingPersonID.FindStringSubmatch(key)
		if m == nil {
			jsonErr(w, 400, "person id required")
			return
		}
		id, _ = strconv.ParseInt(m[1], 10, 64)
	case name != "":
		found, err := findPersonByName(name)
		if err != nil {
			jsonErr(w, 502, "Could not reach TMDB")
			return
		}
		id = found
	default:
		jsonErr(w, 400, "person required")
		return
	}
	if id == 0 {
		jsonErr(w, 404, "Person not found")
		return
	}
	p, err := fetchPerson(id)
	if err != nil {
		jsonErr(w, 404, "Person not found")
		return
	}
	p.Credits = markLibraryCredits(p.Credits)
	jsonResp(w, p)
}
