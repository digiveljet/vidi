<div align="center">

# Vidi

**A private movie & TV tracker you host yourself.**

Remember what you've seen, decide what to watch tonight, and find out where it's streaming,
without handing your viewing history to anyone.

[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Vue](https://img.shields.io/badge/Vue-3-42b883?logo=vuedotjs&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-single_file-003B57?logo=sqlite&logoColor=white)

[Quick start](#-quick-start-docker) · [Features](#-features) · [Screenshots](#-screenshots) · [Apple apps](#-apple-tv-iphone-and-ipad) · [Configuration](#%EF%B8%8F-configuration) · [Exposing Vidi](#-exposing-vidi-safely) · [Development](#%EF%B8%8F-development)

<img src="docs/screenshots/web-library.webp" alt="Vidi in a browser: the library with a Watch next shelf of ten posters above the title index, its filters folded behind a Filters button" width="900">

</div>

> *Vēnī, vīdī, vīcī*: "I came, **I saw**, I conquered."

---

## ✨ Features

**Your library**
- 🎬 **Movies and series in one place.** Each title is simply *Watched* or not yet. A series counts as watched only once every episode is ticked.
- ⭐ **Your own 1–10 rating and notes** on every title, saved as you edit.
- 📺 **Episode tracking.** Tick off single episodes or whole seasons, pulled from TMDB.
- 🍿 **Watch next.** Pin a shortlist; it sits as a poster shelf at the top of your library.
- 🎯 **Ratings from everywhere.** IMDb and Metacritic, plus Rotten Tomatoes (critics and audience), Letterboxd and Trakt with a free [MDBList](https://mdblist.com) key.
- 🔎 **Fast filtering.** Search by title, director or actor. Filter by type, status, availability, and score ranges for any of those ratings (dual-handle sliders). Sort by date added, release date, year or rating.
- 🖼️ **Custom posters.** Upload your own artwork, or let Vidi repair broken poster links.

**Deciding what to watch**
- 📡 **Where to stream.** Subscription, free, ad-supported and rental options per country (data from JustWatch via TMDB), with other countries listed as "VPN options".
- ▶️ **Embedded trailers** with a cinema mode that fills the screen and picks up where the inline trailer stopped, plus a **"More like this"** row on every title.
- 🧭 **Discover.** Trending, upcoming releases, new arrivals on Finnish streaming services, and picks based on your library, all filterable by genre. Titles you already own are marked *In library*, and every preview shows the director and cast.
- 🎭 **Person pages.** Every director and actor links to a page with their photo, bio, what of theirs is already in your library (and how much you have watched), and a full filmography split into directing, acting and writing, where any title can be previewed and added in one click.

**On your Apple devices**
- 📱 **Native Apple TV and iPhone apps.** SwiftUI clients for the same library, for tvOS 17 and iOS 17 or later. The iPhone app also runs on iPad, with a wider layout. Install them from the [public TestFlight beta](https://testflight.apple.com/join/35QjmVm1), or build them yourself with Xcode. See [Apple TV, iPhone and iPad](#-apple-tv-iphone-and-ipad).

**Housekeeping**
- 🌙 **Nightly refresh** at 03:00 (Helsinki time). Repairs posters, finds newly released trailers, fills in missing Rotten Tomatoes scores and refreshes streaming availability.
- 🔔 **Updates feed** tells you when a trailer or RT score appears for something in your library.
- 🌓 **Light, dark and auto themes.** Responsive, keyboard-accessible, and respects reduced motion.
- 🔒 **Private by default.** One SQLite file, no accounts, no telemetry, `noindex` on every response, and bound to `127.0.0.1` out of the box.

---

## 📸 Screenshots

**Web**

<img src="docs/screenshots/web-detail.webp" alt="A title page on the web: poster, ratings, Watched / Watch next / rating actions, director and cast, and the trailer" width="900">

<img src="docs/screenshots/web-discover.webp" alt="Discover: trending titles as a poster grid, with titles already in your library marked In library" width="900">

<img src="docs/screenshots/web-person.webp" alt="A person page for Denis Villeneuve: portrait, bio, six titles in your library with four watched" width="900">

**Apple TV**

<p>
  <img src="docs/screenshots/tvos-library.webp" alt="The library on Apple TV, with the Watch next row" width="49%">
  <img src="docs/screenshots/tvos-detail.webp" alt="A title page on Apple TV" width="49%">
</p>

**iPhone**

<p>
  <img src="docs/screenshots/ios-library.webp" alt="The library on iPhone" width="260">
  &nbsp;
  <img src="docs/screenshots/ios-detail.webp" alt="A title page on iPhone" width="260">
</p>

---

## 🚀 Quick start (Docker)

You need **Docker** with the Compose plugin, plus two free API keys (a third, optional one adds Rotten Tomatoes scores).

**The quick way:** the install script checks Docker, downloads Vidi into `~/vidi`, asks for your API keys and tests them, then starts Vidi. Get your keys first ([step 1](#1-get-your-api-keys-about-5-minutes)), then run:

```bash
curl -fsSL https://raw.githubusercontent.com/digiveljet/vidi/main/install.sh | bash
```

Set `VIDI_DIR=/some/folder` before `bash` to install somewhere else. To read the script before running it, download it with `curl -fsSLO https://raw.githubusercontent.com/digiveljet/vidi/main/install.sh`, then run `bash install.sh`. Prefer to do it by hand? Follow the steps below.

### 1. Get your API keys (about 5 minutes)

| Service | What Vidi uses it for | Where to get it |
|---|---|---|
| **TMDB** | Search, streaming availability, trailers, episodes, Discover, cast, posters | Create an account, then go to **Settings → API** and request a key (choose *Developer*, personal use). Copy the **API Read Access Token**, the long one starting with `eyJ`, **not** the short "API Key". → [themoviedb.org/settings/api](https://www.themoviedb.org/settings/api) |
| **OMDb** | Search, adding titles, IMDb and Metacritic ratings | Request a free key and click the activation link in the email. → [omdbapi.com/apikey.aspx](https://www.omdbapi.com/apikey.aspx) |
| **MDBList** *(optional)* | Rotten Tomatoes critic and audience scores, Letterboxd and Trakt ratings | Sign in, then open **Preferences** and generate an API key. Without it, Vidi works but shows no Rotten Tomatoes scores. → [mdblist.com/preferences](https://mdblist.com/preferences/) |

### 2. Clone and configure

```bash
git clone https://github.com/digiveljet/vidi.git
cd vidi
cp .env.example .env
```

Open `.env` and paste in your keys:

```dotenv
TMDB_READ_TOKEN=eyJhbGciOiJIUzI1NiJ9...
OMDB_API_KEY=a1b2c3d4
MDBLIST_API_KEY=abcdefghijklmnopqrstuvwxy
```

The MDBList key is optional; leave it empty to skip Rotten Tomatoes, Letterboxd and Trakt ratings.

### 3. Start it

```bash
docker compose up -d --build
```

The first build takes a minute or two. Then open **<http://localhost:8794>**, click **Add title**, and search for something you've watched recently. 🎉

Your library lives in `./data/movies.db` and uploaded posters in `./posters/`. Both survive restarts and upgrades. Vidi runs inside the container as an unprivileged user (uid 1000) and takes ownership of both folders when it starts.

> **Want to open Vidi from your phone or another computer?** The compose file only listens on
> `127.0.0.1` on purpose, because Vidi has no login of its own. Read
> [Exposing Vidi safely](#-exposing-vidi-safely) before you change that.

### Updating

Run `./install.sh` again in your Vidi folder, or by hand:

```bash
git pull
docker compose up -d --build
```

Either way your library and keys stay as they are, and database migrations run automatically on startup.

> **Updating to 2026.12.21 or later?** If you open Vidi at a domain name without sign-in, add that name to `.env` as `VIDI_ALLOWED_HOSTS=vidi.example.com`, or Vidi answers **403**. `localhost`, IP addresses and `.local` names need nothing. See [Exposing Vidi safely](#-exposing-vidi-safely).

### Versions

Releases are numbered **year.month.N**, such as `2026.12.1`, with N starting again at 1 each month. Every change to `main` that passes CI is released automatically, with notes, on the [Releases](https://github.com/digiveljet/vidi/releases) page. Changes that only touch documentation are not.

Your Vidi shows its version at the bottom of **Settings**, in the startup log, and at `GET /api/version`. A Docker build works it out from your checkout. A build that isn't on a release reports the nearest release plus the commit, such as `2026.12.1-3-g2c557a5`.

<details>
<summary><b>Plain <code>docker run</code> instead of Compose</b></summary>

```bash
docker build -t vidi .
docker run -d --name vidi --restart unless-stopped \
  -p 127.0.0.1:8794:8794 \
  --env-file .env \
  -v "$PWD/data:/app/data" \
  -v "$PWD/posters:/app/posters" \
  vidi
```

</details>

---

## 🛠️ Install from source (no Docker)

Requirements: **Go 1.26+** (an older Go downloads a newer one by itself) and **[Bun](https://bun.sh)** (npm works too). No C compiler is needed: SQLite is pure Go.

```bash
git clone https://github.com/digiveljet/vidi.git
cd vidi

# 1. Build the web UI → frontend/dist
cd frontend && bun install && bun run build && cd ..

# 2. Build the server, stamped with the release you checked out
go build -ldflags "-X main.version=$(git describe --tags --always)" -o vidi-server ./backend

# 3. Run it
TMDB_READ_TOKEN=eyJ... OMDB_API_KEY=a1b2c3d4 ./vidi-server
# → Vidi running on 127.0.0.1:8794
```

Run the binary **from the repository directory**. It serves the UI from `./frontend/dist` and stores posters in `./posters`, both relative to the working directory.

Instead of passing keys on the command line, you can put them in `~/.secrets/tmdb.env`, `~/.secrets/omdb.env` and `~/.secrets/mdblist.env`, as `KEY=value` lines. A variable set in the environment wins over the same one in these files.

<details>
<summary><b>Run as a systemd service (Linux)</b></summary>

`/etc/systemd/system/vidi.service`:

```ini
[Unit]
Description=Vidi movie tracker
After=network-online.target
Wants=network-online.target

[Service]
User=vidi
WorkingDirectory=/opt/vidi
ExecStart=/opt/vidi/vidi-server
EnvironmentFile=/opt/vidi/.env
Environment=DB_PATH=/opt/vidi/data/movies.db
Restart=on-failure
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=/opt/vidi/data /opt/vidi/posters

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now vidi
journalctl -u vidi -f
```

</details>

---

## 📱 Apple TV, iPhone and iPad

The Apple apps are in a public beta on TestFlight:

<p align="center"><a href="https://testflight.apple.com/join/35QjmVm1"><b>Join the Vidi beta on TestFlight →</b></a></p>

One invite covers Apple TV, iPhone and iPad (tvOS 17 and iOS 17 or later).

1. **Run your own Vidi server first.** The apps have no built-in server or account; they connect to the Vidi you set up above.
2. **Install TestFlight** from the App Store on each device you want Vidi on.
3. **Open the link** on your iPhone, iPad or Mac and choose **Accept**, then **Install**. On Apple TV, open TestFlight there with the same Apple Account and install Vidi from the list.
4. **Connect.** On first launch, enter your Vidi address. HTTPS is required, except for servers on your local network. If your Vidi uses sign-in, also paste a device token from Vidi on the web: **Settings → Apple TV and other devices → Create token**. Make one token per device so you can revoke one without the others.

Good to know:

- **Builds follow Vidi releases.** A new build reaches TestFlight whenever a release changes the apps, so keep your server up to date alongside them. Turn on **Automatic Updates** in TestFlight to get each build without asking.
- **Builds expire after 90 days**, which is how TestFlight works. A fresh build is uploaded well before then, so an installed app keeps working.
- **Feedback:** take a screenshot in the app and choose **Share Beta Feedback**, or use **Send Beta Feedback** in TestFlight. Bugs and ideas are also welcome as [GitHub issues](https://github.com/digiveljet/vidi/issues).
- **Rather build it yourself?** Each app has its own Xcode project; see [apple/README.md](apple/README.md).

---

## ⚙️ Configuration

Everything is configured through environment variables.

| Variable | Default | Description |
|---|---|---|
| `TMDB_READ_TOKEN` | — | **Required.** TMDB API Read Access Token (v4 bearer token). |
| `OMDB_API_KEY` | — | **Required.** OMDb API key. |
| `MDBLIST_API_KEY` | — | Optional. MDBList API key for Rotten Tomatoes (critics and audience), Letterboxd and Trakt ratings. OMDb no longer returns Rotten Tomatoes scores. |
| `DB_PATH` | `movies.db` next to the binary, else in the working directory | Path to the SQLite database. The Docker image sets `/app/data/movies.db`. |
| `HOST` | `127.0.0.1` | Interface to listen on. The port is always **8794**. The Docker image sets `0.0.0.0` *inside* the container; control exposure with the port mapping instead. |
| `VIDI_ALLOWED_HOSTS` | — | Extra hostnames Vidi answers to, comma-separated, such as `vidi.example.com`. Only needed when you open Vidi at a domain name without sign-in. See [Exposing Vidi safely](#-exposing-vidi-safely). |
| `SSO_*`, `VIDI_SSO_CONFIG` | off | Optional signed-JWT gate for identity-provider setups. See [docs/sso.md](docs/sso.md). |

Per-browser preferences live in **Settings** (the gear icon): theme, the streaming country used on title pages, and timezone.

### 🌍 A note on region

Vidi was built in Finland, and some defaults show it:

- The **Finland** availability filter in the library, and Discover's **New on Finnish streaming** tab, are Finland-specific.
- On title pages you can pick from 13 countries in Settings (FI, US, GB, SE, NO, DE, CA, AU, FR, NL, ES, IT, JP). The other countries appear as "VPN options".
- The nightly refresh runs at **03:00 Europe/Helsinki**, and dates are recorded in Helsinki time.

Making these configurable is a great first contribution. See [CONTRIBUTING.md](CONTRIBUTING.md).

### API quotas

The free OMDb tier allows **1,000 requests per day**, and Vidi calls it when you search, preview and add titles, and at night only for posters TMDB can't supply, so day-to-day use stays far below that. The free MDBList tier also allows **1,000 requests per day**. Vidi asks it about each new title once, then re-checks a title weekly, or daily while its IMDb or Rotten Tomatoes rating is still missing. It sends at most 400 requests a night and again 400 shortly after each start, so a very large library fills in over a few days. TMDB has generous rate limits, and Vidi paces its bulk refreshes.

---

## 🔐 Exposing Vidi safely

**Vidi has no built-in user accounts.** Anyone who can reach port 8794 can read and edit your library. That's why Vidi listens only on `127.0.0.1` unless you say otherwise.

Without sign-in, Vidi still keeps other websites out of your library: a page you visit in the same browser can't read it, change it, or use up your OMDb and TMDB quota through it. To do that, Vidi refuses API requests and changes that come from another site, sends no CORS headers, and answers only at addresses it expects: `localhost`, IP addresses, single-word names such as `nas`, and names ending in `.local`, `.internal` or `.home.arpa`. If you open Vidi at any other name, list it, or Vidi replies **403**:

```dotenv
VIDI_ALLOWED_HOSTS=vidi.example.com
```

Scripts, `curl` and the Apple apps are not affected.

How you protect it is your choice. Whatever you pick, make sure only people you trust can reach port 8794:

- **Keep it private.** Leave the loopback binding as it is, or change the compose port to `"8794:8794"` only on a network where you trust every device.
- **Put your own protection in front.** Anything that authenticates people before they reach Vidi works, and Vidi needs no configuration for it.
- **Use Vidi's own sign-in gate.** Vidi can require a signed HS256 JWT on **every** request. The author runs it this way, with [Pocket ID](https://pocket-id.org) as the identity provider. See **[docs/sso.md](docs/sso.md)**.

---

## 💾 Backups

Your data is two things: the SQLite database and the `posters/` folder of custom uploads. Back up both.

```bash
# Consistent snapshot of the database while Vidi is running
sqlite3 data/movies.db ".backup 'vidi-$(date +%F).db'"
tar czf vidi-posters-$(date +%F).tgz posters/
```

`data/movies.db` is where Docker keeps the database. If you run from source, use your `DB_PATH`, or `movies.db` in the repository directory if you haven't set one. Use `.backup` rather than copying the file: a plain copy taken while Vidi is writing can be corrupt.

Keep the copies somewhere other than the machine Vidi runs on. To restore, stop Vidi, put the files back, and start it again.

---

## 🧑‍💻 Development

```bash
# Terminal 1: API server on :8794
TMDB_READ_TOKEN=... OMDB_API_KEY=... go run ./backend

# Terminal 2: Vite dev server with hot reload, proxying /api and /posters to :8794
cd frontend && bun install && bun run dev
# → http://localhost:5173
```

Set `VIDI_BACKEND=http://host:port` to point the Vite proxy somewhere else.

**Tests**

```bash
go test ./...
cd frontend && bun run test
```

### Project layout

```
.
├── backend/               # Go API server (one `main` package)
│   ├── main.go            # Startup, configuration and routes
│   ├── db.go              # SQLite schema and migrations
│   ├── items.go           # Library API: items, posters, search, stats, trailers
│   ├── episodes.go        # Seasons and episode tracking
│   ├── providers.go       # Streaming availability (JustWatch via TMDB)
│   ├── discover.go        # Discover feeds: trending, upcoming, streaming, picks
│   ├── people.go          # Cast and crew filmographies
│   ├── refresh.go         # Nightly refresh job
│   ├── notifications.go   # Updates feed
│   ├── omdb.go · tmdb.go  # API clients
│   ├── search.go          # Search for titles to add: OMDb and TMDB, ranked by similarity
│   ├── mdblist.go         # RT, Letterboxd and Trakt ratings from MDBList
│   ├── rating_filters.go  # Rating range filtering
│   ├── poster_audit.go    # Detect and repair broken poster URLs
│   ├── poster_refresh.go  # Resolve poster art (TMDB first, then OMDb)
│   ├── sso.go             # Optional signed-JWT gate
│   ├── sso_config_file.go # Protected JSON config loader for SSO
│   ├── open_guard.go      # Keeps other websites out while sign-in is off
│   ├── machine_tokens.go  # Device tokens for the Apple apps: create, list, revoke
│   └── version.go         # Build version (year.month.N) and /api/version
├── frontend/              # Vue 3 + Vite + Tailwind CSS v4 single-page app
│   └── src/
│       ├── views/         # One per route: MovieList, MovieDetail, Discover
│       ├── components/    # AppHeader, MovieCard, AddDrawer, Settings…; icons/
│       ├── composables/   # useTheme, useDialogA11y
│       ├── lib/           # UI-free logic and its tests: filters, slider maths, session
│       └── router/
├── apple/                 # Native SwiftUI clients; see apple/README.md
│   ├── tvOS/              # Apple TV app; see apple/tvOS/README.md and INSTALL.md
│   ├── iOS/               # iPhone app, which also runs on iPad
│   ├── AppleShared/       # Swift code and fonts shared by both apps
│   ├── Tools/             # App icon generator for both apps
│   └── testflight.sh      # Uploads both apps to TestFlight for each release
├── docs/
│   ├── sso.md             # SSO deployment guide
│   └── screenshots/       # Images used in this README
├── .github/workflows/     # CI, and the release that tags each green push to main
├── go.mod · go.sum        # Go module (at the root so `go run ./backend` works from here)
├── Dockerfile             # Multi-stage build: Bun → Go → Alpine
└── docker-compose.yml
```

**Stack:** Go standard-library HTTP server · [modernc SQLite](https://gitlab.com/cznic/sqlite) (pure Go) · Vue 3 + Vue Router · Vite · Tailwind CSS v4 · Archivo (OFL) font.

### HTTP API

The UI is a thin client over a small JSON API, which makes it easy to script against. Without SSO there is no authentication.

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/api/items` | List the library. Query: `status`, `type` (comma-separated), `q`, `sort`, `order`, `watch_next=1`, `streaming=1`, `stream_country`, and `_min`/`_max` rating ranges for `imdb`, `rt`, `rta` (RT audience), `lb` (Letterboxd) and `trakt` |
| `POST` | `/api/items` | Add a title: `{"imdb_id":"tt1375666"}` or `{"title":"Dune","year":"2021"}` |
| `GET` `PATCH` `DELETE` | `/api/items/{id}` | Read, update (`status`, `personal_rating`, `notes`, `watch_next`, …) or delete a title |
| `GET` | `/api/items/by-slug/{slug}` | Look up a title by its URL slug |
| `GET` | `/api/items/{id}/providers?country=FI` | Where to watch |
| `GET` | `/api/items/{id}/trailer` · `/similar` | Trailer key · recommendations |
| `POST` | `/api/items/{id}/poster` | Upload a custom poster (multipart field `poster`): JPEG or PNG, up to 20 MB and 8192 pixels on its longest side |
| `GET` | `/api/search?q=…` | Search OMDb and TMDB for titles to add, closest match first, with misspellings allowed (a trailing four-digit year narrows results) |
| `GET` | `/api/stats` | Library counts and average rating |
| `GET` | `/api/version` | The running version, e.g. `{"version":"2026.12.1"}` |
| `GET` `POST` `PATCH` | `/api/episodes/{id}/…` | Seasons, fetching a season from TMDB, watched toggles |
| `GET` | `/api/discover/{trending,upcoming,streaming-fi,picks}` | Discover feeds (`page`, `genre`) |
| `GET` `POST` | `/api/metadata/ratings/missing` | List titles without an IMDb or RT rating · re-check them on MDBList |
| `POST` | `/api/metadata/refresh-all` | Run the nightly refresh now |

```bash
# Example: add Inception and mark it watched with a 9
id=$(curl -s -X POST localhost:8794/api/items -d '{"imdb_id":"tt1375666"}' | jq .id)
curl -s -X PATCH localhost:8794/api/items/$id -d '{"status":"watched","personal_rating":9}'
```

---

## 🩺 Troubleshooting

| Symptom | Likely cause |
|---|---|
| Search finds less than it should, or *Couldn't add that title* | `OMDB_API_KEY` or `TMDB_READ_TOKEN` is missing or wrong, or OMDb's key is not activated (check the email link) or over its daily limit. `curl localhost:8794/api/key-status` shows whether a key is set. |
| No Rotten Tomatoes, Letterboxd or Trakt ratings | `MDBLIST_API_KEY` isn't set. OMDb no longer returns Rotten Tomatoes scores. With a key, scores fill in shortly after Vidi starts; **Settings** can re-check titles that still lack one. |
| Discover says *Nothing found*; no trailers or streaming info | `TMDB_READ_TOKEN` is missing or wrong. You need the long **Read Access Token**, not the short v3 API key. |
| Page loads from another device but shows nothing / connection refused | Vidi listens on loopback by default. See [Exposing Vidi safely](#-exposing-vidi-safely). |
| Blank page when running from source | The UI hasn't been built. Run `cd frontend && bun run build` and start the server from the repo root. |
| `docker compose` complains about `.env` | Run `cp .env.example .env` first. |
| *This Vidi is not set up to answer at "…"* (403) | You opened Vidi at a hostname it doesn't know. Add it to `VIDI_ALLOWED_HOSTS` and restart. See [Exposing Vidi safely](#-exposing-vidi-safely). |
| Saving works in a script but the page says it couldn't save (403 *Offsite mutation forbidden*) | Something in front of Vidi replaces the `Host` header over plain HTTP. Pass the original `Host` through, or add your hostname to `VIDI_ALLOWED_HOSTS`. |
| Port 8794 already in use | The port is fixed. Stop the other process, or map a different host port in Docker, e.g. `"127.0.0.1:9000:8794"`. |

---

## 🙏 Credits

<img src="https://www.themoviedb.org/assets/2/v4/logos/v2/blue_short-8e7b30f73a4020692ccca9c88bafe5dcb6f8a62a4c6bc55cd9ba82bb2cd95f6c.svg" alt="TMDB" height="14">&nbsp; This product uses the TMDB API but is not endorsed or certified by TMDB.

- Movie metadata and ratings from [OMDb API](https://www.omdbapi.com).
- Rotten Tomatoes, Letterboxd and Trakt ratings from [MDBList](https://mdblist.com).
- Streaming availability data by [JustWatch](https://www.justwatch.com), via TMDB.
- Trailers are embedded from YouTube.
- [Archivo](https://fonts.google.com/specimen/Archivo) typeface, SIL Open Font License.

Vidi is a personal project and isn't affiliated with IMDb, Rotten Tomatoes, Metacritic, Letterboxd, Trakt or any streaming service.

## 📄 License

[MIT](LICENSE)
