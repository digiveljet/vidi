package main

import (
	"encoding/json"
	"net/http"
	"time"
)

var omdbClient = &http.Client{Timeout: 15 * time.Second}

func omdbGet(imdbID, title, year string) (map[string]any, error) {
	params := map[string]string{"apikey": omdbKey, "plot": "short"}
	if imdbID != "" {
		params["i"] = imdbID
	} else {
		params["t"] = title
		if year != "" {
			params["y"] = year
		}
	}
	var result map[string]any
	if err := omdbFetch(params, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func omdbFetch(params map[string]string, out any) error {
	req, _ := http.NewRequest("GET", "https://www.omdbapi.com/", nil)
	q := req.URL.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	req.URL.RawQuery = q.Encode()
	resp, err := omdbClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}

func extractRT(data map[string]any) string {
	ratings, _ := data["Ratings"].([]any)
	for _, r := range ratings {
		m, _ := r.(map[string]any)
		if m["Source"] == "Rotten Tomatoes" {
			return str(m["Value"])
		}
	}
	return "N/A"
}
