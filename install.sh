#!/usr/bin/env bash
# Installs or updates Vidi with Docker.
#
#   curl -fsSL https://raw.githubusercontent.com/digiveljet/vidi/main/install.sh | bash
#
# or, inside a clone: ./install.sh. Running it again updates Vidi and keeps your
# library and keys. VIDI_DIR picks where a fresh clone goes (default ~/vidi);
# TMDB_READ_TOKEN and OMDB_API_KEY in the environment skip the prompts.
set -euo pipefail

REPO_URL="https://github.com/digiveljet/vidi.git"
URL="http://localhost:8794"

if [ -t 1 ]; then
	B=$'\033[1m' DIM=$'\033[2m' RED=$'\033[31m' GRN=$'\033[32m' YLW=$'\033[33m' RST=$'\033[0m'
else
	B="" DIM="" RED="" GRN="" YLW="" RST=""
fi

step() { printf '\n%s==> %s%s\n' "$B" "$*" "$RST"; }
ok() { printf '%s✓%s %s\n' "$GRN" "$RST" "$*"; }
warn() { printf '%s!%s %s\n' "$YLW" "$RST" "$*" >&2; }
die() {
	printf '%sError:%s %s\n' "$RED" "$RST" "$*" >&2
	exit 1
}

# `curl | bash` gives the script's stdin to bash, so prompts read the terminal.
has_tty() { (: </dev/tty) 2>/dev/null; }

is_checkout() { [ -f "$1/docker-compose.yml" ] && [ -f "$1/backend/main.go" ]; }

# ── Requirements ──────────────────────────────────────────────────────────────

step "Checking requirements"
command -v git >/dev/null 2>&1 || die "Git is not installed. Install it and run this again."
command -v curl >/dev/null 2>&1 || die "curl is not installed. Install it and run this again."
command -v docker >/dev/null 2>&1 ||
	die "Docker is not installed. Get it from https://docs.docker.com/get-docker/ and run this again."
docker compose version >/dev/null 2>&1 ||
	die "The Docker Compose plugin is missing. See https://docs.docker.com/compose/install/"
if ! docker info >/dev/null 2>&1; then
	if [ "$(uname)" = Darwin ]; then
		die "Docker is not running. Start Docker Desktop, wait until it says it is running, and run this again."
	fi
	die "Docker is not running, or this user can't use it. Start it with: sudo systemctl start docker
       If it is running, add yourself to the docker group: sudo usermod -aG docker \$USER, then log out and in again."
fi
ok "Git, curl, Docker $(docker version --format '{{.Server.Version}}' 2>/dev/null || true) and Compose $(docker compose version --short 2>/dev/null || true)"

# ── Get the code ──────────────────────────────────────────────────────────────

script_dir=""
if [ -n "${BASH_SOURCE[0]:-}" ] && [ -f "${BASH_SOURCE[0]}" ]; then
	script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
fi

if [ -n "$script_dir" ] && is_checkout "$script_dir"; then
	dir=$script_dir
else
	dir=${VIDI_DIR:-$HOME/vidi}
fi

if is_checkout "$dir"; then
	step "Updating Vidi in $dir"
	if git -C "$dir" pull --ff-only --quiet; then
		ok "Up to date: $(git -C "$dir" describe --tags --always 2>/dev/null)"
	else
		warn "Couldn't pull the latest code (local changes or another branch?). Continuing with what's there."
	fi
elif [ -e "$dir" ] && [ -n "$(ls -A "$dir" 2>/dev/null)" ]; then
	die "$dir already exists and isn't a Vidi folder. Choose another place with VIDI_DIR=/path/to/vidi."
else
	step "Downloading Vidi into $dir"
	git clone --quiet "$REPO_URL" "$dir"
	ok "Downloaded $(git -C "$dir" describe --tags --always 2>/dev/null)"
fi

cd "$dir"

# ── API keys ──────────────────────────────────────────────────────────────────

env_file="$dir/.env"
new_env=0
if [ ! -f "$env_file" ]; then
	cp .env.example "$env_file"
	new_env=1
fi
chmod 600 "$env_file"

env_get() {
	sed -n "s/^$1=//p" "$env_file" | tail -n 1 | sed -e 's/^["'\'']//' -e 's/["'\'']$//'
}

env_set() {
	local key=$1 value=$2 tmp
	tmp=$(mktemp "$env_file.XXXXXX")
	if grep -q "^$key=" "$env_file"; then
		awk -v k="$key" -v v="$value" 'index($0, k "=") == 1 { print k "=" v; next } { print }' "$env_file" >"$tmp"
	else
		cat "$env_file" >"$tmp"
		if [ -s "$tmp" ] && [ -n "$(tail -c 1 "$tmp")" ]; then echo >>"$tmp"; fi
		printf '%s=%s\n' "$key" "$value" >>"$tmp"
	fi
	chmod 600 "$tmp"
	mv "$tmp" "$env_file"
}

# Each check returns 0 when the key works, 1 when it's wrong (after saying why)
# and 2 when it couldn't be checked, such as when offline.
# Keys go to curl on stdin so they don't show up in the process list.
check_tmdb() {
	[[ $1 =~ ^eyJ[A-Za-z0-9._-]+$ ]] || {
		warn "That isn't a TMDB Read Access Token. Copy the long one that starts with eyJ, not the short \"API Key\"."
		return 1
	}
	local code
	code=$(printf 'header = "Authorization: Bearer %s"\n' "$1" |
		curl -sS -K - -o /dev/null -w '%{http_code}' --max-time 15 \
			https://api.themoviedb.org/3/authentication 2>/dev/null) || code=000
	case $code in
	200) return 0 ;;
	401) warn "TMDB didn't accept that token." && return 1 ;;
	*) warn "Couldn't reach TMDB to check the token (HTTP $code). Keeping it." && return 2 ;;
	esac
}

check_omdb() {
	[[ $1 =~ ^[A-Za-z0-9]+$ ]] || {
		warn "That isn't an OMDb key. It's a short code of letters and digits, such as a1b2c3d4."
		return 1
	}
	local body err
	body=$(printf 'url = "https://www.omdbapi.com/?apikey=%s&i=tt1375666"\n' "$1" |
		curl -sS -K - --max-time 15 2>/dev/null) || body=""
	case $body in
	*'"Response":"True"'*) return 0 ;;
	*'"Error":'*)
		err=$(printf '%s' "$body" | sed -n 's/.*"Error":"\([^"]*\)".*/\1/p')
		if [[ $err == *"limit"* ]]; then
			warn "OMDb says: $err Keeping the key; it works again tomorrow."
			return 2
		fi
		warn "OMDb says: $err If the key is new, click the activation link in the email from OMDb first."
		return 1
		;;
	*) warn "Couldn't reach OMDb to check the key. Keeping it." && return 2 ;;
	esac
}

check_mdblist() {
	[[ $1 =~ ^[A-Za-z0-9]+$ ]] || {
		warn "That isn't an MDBList API key. It's a code of letters and digits."
		return 1
	}
	local code
	code=$(printf 'url = "https://api.mdblist.com/user?apikey=%s"\n' "$1" |
		curl -sS -K - -o /dev/null -w '%{http_code}' --max-time 15 2>/dev/null) || code=000
	case $code in
	200) return 0 ;;
	401 | 403) warn "MDBList didn't accept that key." && return 1 ;;
	*) warn "Couldn't reach MDBList to check the key (HTTP $code). Keeping it." && return 2 ;;
	esac
}

# configure_key required|optional VAR check_fn title help...
# An optional key is asked for once: on a new install, or when .env predates it.
configure_key() {
	local need=$1 var=$2 check=$3 title=$4 value status
	shift 4
	value=${!var:-}
	[ -n "$value" ] || value=$(env_get "$var")

	if [ -n "$value" ]; then
		status=0
		"$check" "$value" || status=$?
		if [ "$status" != 1 ]; then
			env_set "$var" "$value"
			[ "$status" = 0 ] && ok "$title works"
			return
		fi
	fi

	if [ "$need" = optional ]; then
		if [ -z "$value" ] && [ "$new_env" = 0 ] && grep -q "^$var=" "$env_file"; then
			return
		fi
		if ! has_tty; then
			[ -n "$value" ] || env_set "$var" ""
			warn "Skipped the optional $title. Add $var to $env_file later to turn it on."
			return
		fi
	fi
	has_tty || die "$var is missing or wrong, and there is no terminal to ask for it. Set it in the environment, like: curl -fsSL … | $var=… bash"

	local heading=$title
	[ "$need" = optional ] && heading="$title (optional)"
	printf '\n%s%s%s\n' "$B" "$heading" "$RST" >/dev/tty
	local line
	for line in "$@"; do printf '%s  %s%s\n' "$DIM" "$line" "$RST" >/dev/tty; done
	local prompt='Paste it here (hidden): '
	[ "$need" = optional ] && prompt='Paste it here (hidden), or press Enter to skip: '
	while :; do
		printf '%s' "$prompt" >/dev/tty
		IFS= read -rs value </dev/tty
		printf '\n' >/dev/tty
		value=$(printf '%s' "$value" | tr -d '[:space:]')
		if [ -z "$value" ]; then
			[ "$need" = optional ] || continue
			env_set "$var" ""
			printf '%sSkipped. Add %s to %s later to turn it on.%s\n' "$DIM" "$var" "$env_file" "$RST"
			return
		fi
		status=0
		"$check" "$value" || status=$?
		if [ "$status" != 1 ]; then
			env_set "$var" "$value"
			[ "$status" = 0 ] && ok "$title works"
			return
		fi
	done
}

step "Setting up API keys (free, about 5 minutes if you don't have them yet)"
configure_key required TMDB_READ_TOKEN check_tmdb "TMDB API Read Access Token" \
	"Used for streaming availability, trailers, episodes, Discover and cast." \
	"Create an account, then go to Settings → API and request a key (Developer, personal use)." \
	"Copy the long \"API Read Access Token\" that starts with eyJ, not the short \"API Key\"." \
	"https://www.themoviedb.org/settings/api"
configure_key required OMDB_API_KEY check_omdb "OMDb API key" \
	"Used for search, adding titles, and IMDb and Metacritic ratings." \
	"Request a free key and click the activation link in the email." \
	"https://www.omdbapi.com/apikey.aspx"
configure_key optional MDBLIST_API_KEY check_mdblist "MDBList API key" \
	"Adds Rotten Tomatoes critic and audience scores, Letterboxd and Trakt ratings." \
	"Without it Vidi works, but shows no Rotten Tomatoes scores." \
	"Sign in, open Preferences and generate an API key." \
	"https://mdblist.com/preferences/"

# ── Start ─────────────────────────────────────────────────────────────────────

step "Building and starting Vidi (the first build takes a minute or two)"
docker compose up -d --build

printf 'Waiting for Vidi to answer'
version=""
for _ in $(seq 1 60); do
	if version=$(curl -fsS --max-time 2 http://127.0.0.1:8794/api/version 2>/dev/null); then
		break
	fi
	version=""
	printf '.'
	sleep 1
done
printf '\n'

if [ -z "$version" ]; then
	docker compose logs --tail 30 vidi >&2 || true
	die "Vidi didn't start within a minute. The log is above; see also the Troubleshooting section of the README."
fi
version=$(printf '%s' "$version" | sed -n 's/.*"version":"\([^"]*\)".*/\1/p')

cat <<EOF

${GRN}${B}Vidi ${version} is running:${RST} ${B}${URL}${RST}

  Folder     $dir
  Library    data/movies.db and posters/ (back these up)
  Update     run ./install.sh again in that folder
  Logs       docker compose logs -f
  Stop       docker compose down

Vidi only listens on this computer, because it has no login of its own.
Before opening it to other devices, read:
https://github.com/digiveljet/vidi#-exposing-vidi-safely
EOF
