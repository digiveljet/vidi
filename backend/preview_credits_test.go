package main

import (
	"reflect"
	"testing"
)

func names(ps []CreditPerson) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return out
}

func TestPreviewCreditsMovie(t *testing.T) {
	detail := map[string]any{"credits": map[string]any{
		"crew": []any{
			map[string]any{"id": 137427.0, "name": "Denis Villeneuve", "job": "Director"},
			map[string]any{"id": 947.0, "name": "Hans Zimmer", "job": "Original Music Composer"},
			map[string]any{"id": 137427.0, "name": "Denis Villeneuve", "job": "Director"},
		},
		"cast": []any{
			map[string]any{"name": "A"}, map[string]any{"name": "B"}, map[string]any{"name": "C"},
			map[string]any{"name": "D"}, map[string]any{"name": "E"}, map[string]any{"name": "F"},
		},
	}}
	d, c := previewCredits(detail)
	if !reflect.DeepEqual(d, []CreditPerson{{137427, "Denis Villeneuve"}}) {
		t.Errorf("directors = %v", d)
	}
	if !reflect.DeepEqual(names(c), []string{"A", "B", "C", "D", "E"}) {
		t.Errorf("cast = %v", c)
	}
}

func TestPreviewCreditsSeriesUsesCreators(t *testing.T) {
	detail := map[string]any{
		"created_by": []any{map[string]any{"id": 12.0, "name": "Chris Carter"}},
		"credits":    map[string]any{"crew": []any{map[string]any{"name": "Rob Bowman", "job": "Director"}}},
	}
	d, c := previewCredits(detail)
	if !reflect.DeepEqual(d, []CreditPerson{{12, "Chris Carter"}}) || len(c) != 0 {
		t.Errorf("directors = %v cast = %v", d, c)
	}
}
