package main

import (
	"fmt"
	"net/url"
	"strings"
)

// Resolve against the exact IMDb identity; never replace artwork using a fuzzy title match.
func resolvePoster(imdb, typ string) (string, string) {
	tmdbID, media := findTMDB(imdb, typ)
	if tmdbID != 0 {
		var detail map[string]any
		tmdbGet(fmt.Sprintf("/3/%s/%d?language=en-US", media, tmdbID), &detail)
		if path := str(detail["poster_path"]); strings.HasPrefix(path, "/") {
			return "https://image.tmdb.org/t/p/w500" + path, "https://image.tmdb.org/t/p/w300" + path
		}
	}
	if data, err := omdbGet(imdb, "", ""); err == nil {
		poster := str(data["Poster"])
		if u, err := url.Parse(poster); err == nil && u.Scheme == "https" && u.Host != "" {
			return poster, poster
		}
	}
	return "", ""
}
