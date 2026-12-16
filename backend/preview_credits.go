package main

// CreditPerson is a person named in a title preview, linkable to /person/{id}.
type CreditPerson struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// previewCredits picks the people shown in a Discover preview from a TMDB
// detail response with append_to_response=credits: directors (or a series'
// creators) and the top-billed cast, capped at five.
func previewCredits(detail map[string]any) (directors, cast []CreditPerson) {
	directors, cast = []CreditPerson{}, []CreditPerson{}
	add := func(list []CreditPerson, m map[string]any) []CreditPerson {
		name := str(m["name"])
		id, _ := m["id"].(float64)
		if name == "" {
			return list
		}
		for _, p := range list {
			if p.Name == name {
				return list
			}
		}
		return append(list, CreditPerson{int64(id), name})
	}
	if creators, ok := detail["created_by"].([]any); ok {
		for _, c := range creators {
			if m, ok := c.(map[string]any); ok {
				directors = add(directors, m)
			}
		}
	}
	credits, _ := detail["credits"].(map[string]any)
	if len(directors) == 0 {
		if crew, ok := credits["crew"].([]any); ok {
			for _, c := range crew {
				if m, ok := c.(map[string]any); ok && str(m["job"]) == "Director" {
					directors = add(directors, m)
				}
			}
		}
	}
	if people, ok := credits["cast"].([]any); ok {
		for _, c := range people {
			if len(cast) == 5 {
				break
			}
			if m, ok := c.(map[string]any); ok {
				cast = add(cast, m)
			}
		}
	}
	return directors, cast
}
