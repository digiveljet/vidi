package main

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var ratingDecimal = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)$`)

type ratingRange struct {
	min, max *float64
	ceiling  float64
	percent  bool
}

func parseRatingRange(q url.Values, source string, ceiling float64, percent bool) (ratingRange, error) {
	result := ratingRange{ceiling: ceiling, percent: percent}
	for _, bound := range []struct {
		suffix string
		target **float64
	}{{"min", &result.min}, {"max", &result.max}} {
		key := source + "_" + bound.suffix
		if len(q[key]) > 1 {
			return result, fmt.Errorf("%s must be specified once", key)
		}
		raw := strings.TrimSpace(q.Get(key))
		if raw == "" {
			continue
		}
		value, ok := parseRatingNumber(raw, ceiling)
		if !ok {
			return result, fmt.Errorf("%s must be a number from 0 to %g", key, ceiling)
		}
		*bound.target = &value
	}
	// Reversed endpoints describe the same inclusive interval in the API and UI.
	if result.min != nil && result.max != nil && *result.min > *result.max {
		result.min, result.max = result.max, result.min
	}
	return result, nil
}

func parseRatingNumber(raw string, ceiling float64) (float64, bool) {
	if !ratingDecimal.MatchString(raw) {
		return 0, false
	}
	value, err := strconv.ParseFloat(raw, 64)
	return value, err == nil && !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && value <= ceiling
}

func (r ratingRange) matches(raw any) bool {
	if r.min == nil && r.max == nil {
		return true
	}
	text, ok := raw.(string)
	if !ok {
		return false
	}
	text = strings.TrimSpace(text)
	if r.percent {
		text = strings.TrimSpace(strings.TrimSuffix(text, "%"))
	}
	value, ok := parseRatingNumber(text, r.ceiling)
	return ok && (r.min == nil || value >= *r.min) && (r.max == nil || value <= *r.max)
}

// libraryRatingSources maps each filter's query prefix to its stored column.
var libraryRatingSources = []struct {
	query, column string
	ceiling       float64
	percent       bool
}{
	{"imdb", "imdb_rating", 10, false},
	{"rt", "rt_score", 100, true},
	{"rta", "rt_audience", 100, true},
	{"lb", "letterboxd", 5, false},
	{"trakt", "trakt", 100, true},
}

type columnRange struct {
	column string
	ratingRange
}

func parseLibraryRatingRanges(q url.Values) ([]columnRange, error) {
	var ranges []columnRange
	for _, s := range libraryRatingSources {
		r, err := parseRatingRange(q, s.query, s.ceiling, s.percent)
		if err != nil {
			return nil, err
		}
		if r.min != nil || r.max != nil {
			ranges = append(ranges, columnRange{s.column, r})
		}
	}
	return ranges, nil
}

// Ratings are stored as provider text (IMDb "8.1", RT "92%" or "N/A").
// Filter the already materialized, sorted library rather than using SQLite CAST,
// which would turn missing/malformed ratings into zero. No query values enter SQL.
func filterLibraryRatings(items []map[string]any, ranges []columnRange) []map[string]any {
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		ok := true
		for _, r := range ranges {
			if !r.matches(item[r.column]) {
				ok = false
				break
			}
		}
		if ok {
			result = append(result, item)
		}
	}
	return result
}
