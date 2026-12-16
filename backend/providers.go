package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"
)

type CountryProviders struct {
	Country  string              `json:"country"`
	Flag     string              `json:"flag"`
	Link     string              `json:"link"`
	Flatrate []map[string]string `json:"flatrate"`
	Rent     []map[string]string `json:"rent"`
}

type ProvidersResult struct {
	Country   string              `json:"country"`
	Flag      string              `json:"flag"`
	Link      string              `json:"link"`
	Providers []map[string]string `json:"providers"`
	Rent      []map[string]string `json:"rent"`
	Other     []CountryProviders  `json:"other"`
	Source    string              `json:"source,omitempty"`
	UpdatedAt string              `json:"updated_at,omitempty"`
}

// All supported countries — first entry is the default (FI)
var allCountries = []struct{ code, name, flag string }{
	{"FI", "Finland", "🇫🇮"},
	{"US", "United States", "🇺🇸"},
	{"GB", "United Kingdom", "🇬🇧"},
	{"SE", "Sweden", "🇸🇪"},
	{"NO", "Norway", "🇳🇴"},
	{"DE", "Germany", "🇩🇪"},
	{"CA", "Canada", "🇨🇦"},
	{"AU", "Australia", "🇦🇺"},
	{"FR", "France", "🇫🇷"},
	{"NL", "Netherlands", "🇳🇱"},
	{"ES", "Spain", "🇪🇸"},
	{"IT", "Italy", "🇮🇹"},
	{"JP", "Japan", "🇯🇵"},
}

func migrateOldProviderCaches() {
	// Fetch old-format provider caches (v=null) and replace with new raw format
	rows, err := db.Query(`SELECT id, imdb_id, type FROM items WHERE providers_fi IS NOT NULL AND json_extract(providers_fi,'$.v') IS NULL AND imdb_id IS NOT NULL AND imdb_id != '' LIMIT 300`)
	if err != nil {
		return
	}
	var ids []struct {
		id        int64
		imdb, typ string
	}
	for rows.Next() {
		var id int64
		var imdb, typ sql.NullString
		rows.Scan(&id, &imdb, &typ)
		if imdb.Valid && imdb.String != "" {
			ids = append(ids, struct {
				id        int64
				imdb, typ string
			}{id, imdb.String, typ.String})
		}
	}
	rows.Close()
	log.Printf("[migration] refreshing %d old-format provider caches", len(ids))
	for i, item := range ids {
		raw := fetchRawProviders(item.imdb, item.typ)
		if raw != nil {
			db.Exec("UPDATE items SET providers_fi=? WHERE id=?", providerCacheJSON(raw), item.id)
		}
		if i > 0 && i%10 == 0 {
			time.Sleep(500 * time.Millisecond)
		} // rate limit
	}
	log.Printf("[migration] provider cache migration complete")
}

type providerRefreshItem struct {
	id        int64
	imdb, typ string
}

func providerCacheJSON(raw map[string]any) string {
	b, err := json.Marshal(map[string]any{
		"v": 3, "raw": raw, "updated_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return ""
	}
	return string(b)
}

func refreshAllProviderCaches() (updated, failed int) {
	rows, err := db.Query(`SELECT id, imdb_id, type FROM items WHERE imdb_id IS NOT NULL AND imdb_id != '' ORDER BY id`)
	if err != nil {
		log.Printf("[availability] list items failed: %v", err)
		return 0, 1
	}
	var items []providerRefreshItem
	for rows.Next() {
		var id int64
		var imdbID, typ sql.NullString
		if err := rows.Scan(&id, &imdbID, &typ); err == nil && imdbID.Valid && imdbID.String != "" {
			items = append(items, providerRefreshItem{id, imdbID.String, typ.String})
		}
	}
	rows.Close()

	for i, item := range items {
		raw := fetchRawProviders(item.imdb, item.typ)
		if raw == nil {
			failed++
			continue
		}
		cache := providerCacheJSON(raw)
		if cache == "" {
			failed++
			continue
		}
		if _, err := db.Exec("UPDATE items SET providers_fi=? WHERE id=?", cache, item.id); err != nil {
			failed++
			continue
		}
		updated++
		if i > 0 && i%10 == 0 {
			time.Sleep(250 * time.Millisecond)
		}
	}
	return updated, failed
}

func fetchRawProviders(imdbID, mediaType string) map[string]any {
	if imdbID == "" || tmdbToken == "" {
		return nil
	}
	tmdbID, mtype := findTMDB(imdbID, mediaType)
	if tmdbID == 0 {
		return nil
	}
	var result map[string]any
	tmdbGet(fmt.Sprintf("/3/%s/%d/watch/providers", mtype, tmdbID), &result)
	results, _ := result["results"].(map[string]any)
	return results
}

// providerExclusions contains verified stale upstream offers. TMDB's watch-provider
// feed is supplied by JustWatch and can lag provider removals. Keep corrections
// narrow (title + country + provider) so valid catalog entries remain untouched.
var providerExclusions = map[string]map[string]map[string]bool{
	"tt0457430": {
		"FI": {"Blockbuster": true, "Telia Play": true},
	},
}

func isProviderExcluded(imdbID, country, name string) bool {
	byCountry, ok := providerExclusions[imdbID]
	if !ok {
		return false
	}
	providers, ok := byCountry[country]
	return ok && providers[name]
}

func processProviders(results map[string]any, country, imdbID string) *ProvidersResult {
	out := &ProvidersResult{Providers: []map[string]string{}, Rent: []map[string]string{}, Other: []CountryProviders{}}
	if results == nil {
		return out
	}

	// Find country metadata
	for _, c := range allCountries {
		if c.code == country {
			out.Country = c.name
			out.Flag = c.flag
			break
		}
	}
	if out.Country == "" {
		out.Country = country
		out.Flag = "🌍"
	}

	// Primary country providers
	primary, _ := results[country].(map[string]any)
	link, _ := primary["link"].(string)
	out.Link = safeWebURL(link)

	primaryIDs := map[float64]bool{}
	// Subscription, ad-supported, and library-card/free offers all mean the
	// title can be watched without a one-off rental. Preserve TMDB's ordering.
	for _, category := range []string{"flatrate", "free", "ads"} {
		if offers, _ := primary[category].([]any); len(offers) > 0 {
			for _, p := range offers {
				pm, _ := p.(map[string]any)
				name := str(pm["provider_name"])
				id, _ := pm["provider_id"].(float64)
				if isProviderExcluded(imdbID, country, name) || primaryIDs[id] {
					continue
				}
				out.Providers = append(out.Providers, map[string]string{"id": strconv.Itoa(int(id)), "name": name, "logo": str(pm["logo_path"])})
				primaryIDs[id] = true
			}
		}
	}
	if rent, _ := primary["rent"].([]any); len(rent) > 0 {
		for _, p := range rent {
			pm, _ := p.(map[string]any)
			id, _ := pm["provider_id"].(float64)
			name := str(pm["provider_name"])
			if !primaryIDs[id] && !isProviderExcluded(imdbID, country, name) {
				out.Rent = append(out.Rent, map[string]string{"id": strconv.Itoa(int(id)), "name": name, "logo": str(pm["logo_path"])})
				primaryIDs[id] = true
			}
		}
	}

	// Other countries (skip primary country)
	for _, c := range allCountries {
		if c.code == country {
			continue
		}
		cr, _ := results[c.code].(map[string]any)
		if cr == nil {
			continue
		}
		link, _ := cr["link"].(string)
		link = safeWebURL(link)

		flatrateProviders := []map[string]string{}
		if flatrate, _ := cr["flatrate"].([]any); len(flatrate) > 0 {
			for _, p := range flatrate {
				pm, _ := p.(map[string]any)
				id, _ := pm["provider_id"].(float64)
				if primaryIDs[id] {
					continue
				}
				flatrateProviders = append(flatrateProviders, map[string]string{"name": str(pm["provider_name"]), "logo": str(pm["logo_path"])})
			}
		}
		rentProviders := []map[string]string{}
		if rent, _ := cr["rent"].([]any); len(rent) > 0 {
			for _, p := range rent {
				pm, _ := p.(map[string]any)
				id, _ := pm["provider_id"].(float64)
				if primaryIDs[id] {
					continue
				}
				rentProviders = append(rentProviders, map[string]string{"name": str(pm["provider_name"]), "logo": str(pm["logo_path"])})
			}
		}
		if len(flatrateProviders) == 0 && len(rentProviders) == 0 {
			continue
		}
		out.Other = append(out.Other, CountryProviders{Country: c.name, Flag: c.flag, Link: link, Flatrate: flatrateProviders, Rent: rentProviders})
	}

	return out
}
