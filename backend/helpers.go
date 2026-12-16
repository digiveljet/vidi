package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func validCountryCode(s string) bool {
	return len(s) == 2 && s[0] >= 'A' && s[0] <= 'Z' && s[1] >= 'A' && s[1] <= 'Z'
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func placeholders(n int) string {
	p := make([]string, n)
	for i := range p {
		p[i] = "?"
	}
	return strings.Join(p, ",")
}

func slugify(title, year string) string {
	s := strings.ToLower(title)
	// Remove non-alphanumeric except spaces and hyphens
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == ' ' || r == '-' {
			b.WriteRune(r)
		}
	}
	s = strings.Join(strings.Fields(b.String()), "-")
	if year != "" {
		s += "-" + year
	}
	if s == "" {
		s = fmt.Sprintf("title-%d", time.Now().UnixNano())
	}
	// Ensure uniqueness
	base, candidate, n := s, s, 2
	for {
		var count int
		db.QueryRow("SELECT COUNT(*) FROM items WHERE slug=?", candidate).Scan(&count)
		if count == 0 {
			break
		}
		candidate = fmt.Sprintf("%s-%d", base, n)
		n++
	}
	return candidate
}

// loadEnv reads KEY=value lines from path into the environment. Variables that
// already have a value win, so a file can't override what a deployment passes in.
func loadEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		if os.Getenv(key) == "" {
			os.Setenv(key, strings.TrimSpace(parts[1]))
		}
	}
}
