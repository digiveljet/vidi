package main

import "testing"

func TestNormalizeStatus(t *testing.T) {
	for in, want := range map[any]string{"watched": "watched", "watching": "want_to_watch", "dropped": "want_to_watch", "want_to_watch": "want_to_watch", "": "want_to_watch", nil: "want_to_watch", 1: "want_to_watch"} {
		if got := normalizeStatus(in); got != want {
			t.Errorf("normalizeStatus(%v) = %q, want %q", in, got, want)
		}
	}
}
