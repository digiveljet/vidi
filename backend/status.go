package main

// normalizeStatus maps any status value to the two supported states.
func normalizeStatus(v any) string {
	if s, _ := v.(string); s == "watched" {
		return "watched"
	}
	return "want_to_watch"
}
