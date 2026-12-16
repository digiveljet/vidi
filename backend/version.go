package main

import (
	"net/http"
	"runtime/debug"
)

// version is stamped at build time:
//
//	go build -ldflags "-X main.version=$(git describe --tags --always)" ./backend
//
// Releases are numbered year.month.N, with N restarting at 1 each month. The
// release workflow (.github/workflows/release.yml) creates them as git tags.
var version = "dev"

// appVersion returns the stamped version. An unstamped build from a git
// checkout reports "dev+<commit>", using the commit Go records automatically.
func appVersion() string {
	if version != "dev" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return version
	}
	var revision string
	modified := false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if len(revision) < 7 {
		return version
	}
	v := version + "+" + revision[:7]
	if modified {
		v += ".modified"
	}
	return v
}

func handleVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	jsonResp(w, map[string]string{"version": appVersion()})
}
