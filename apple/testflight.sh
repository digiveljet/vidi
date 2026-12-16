#!/usr/bin/env bash
# Upload the Apple TV and iPhone apps to TestFlight, automatically for each new
# Vidi release (the year.month.N tags made by .github/workflows/release.yml).
#
#   apple/testflight.sh install     # check for new releases every 15 minutes (launchd)
#   apple/testflight.sh status      # last upload, and whether checking is on
#   apple/testflight.sh retry       # try the newest release again after a failed upload
#   apple/testflight.sh uninstall   # stop checking
#   apple/testflight.sh check       # what launchd runs: upload the newest release if its apps changed
#   apple/testflight.sh upload      # archive and upload this checkout; it must be on a release tag
#
# A release is uploaded only when something under apple/ changed since the last
# upload, so server-only releases don't send testers an identical build, or when
# the last upload is over 60 days old, before TestFlight's 90-day expiry. The
# release number is both the version and the build number, e.g. 2026.12.4.
#
# Settings live in ~/.config/vidi/testflight.env (see apple/README.md → TestFlight):
#   TEAM_ID         Apple Developer team ID
#   ASC_KEY_ID      App Store Connect API key ID
#   ASC_ISSUER_ID   App Store Connect issuer ID
#   ASC_KEY_PATH    the key's .p8 file (default ~/.config/vidi/AuthKey_<ASC_KEY_ID>.p8)
#
# Written for macOS's /bin/bash 3.2, which launchd uses.
set -euo pipefail

CONFIG="$HOME/.config/vidi/testflight.env"
STATE_DIR="$HOME/Library/Application Support/vidi-testflight"
LOG="$HOME/Library/Logs/vidi-testflight.log"
LABEL="vidi.testflight"
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"
REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RELEASE_RE='^[0-9]{4}\.[0-9]{1,2}\.[0-9]+$'

say()  { printf '%s  %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
fail() { say "✗ $*" >&2; exit 1; }
notify() { osascript -e "display notification \"$1\" with title \"Vidi TestFlight\"" >/dev/null 2>&1 || true; }

# True when the last upload is older than 60 days (TestFlight builds expire after 90).
upload_is_old() {
  local f="$STATE_DIR/last-uploaded"
  [[ -f "$f" ]] && (( $(date +%s) - $(stat -f %m "$f") > 60 * 86400 ))
}

# Newest year.month.N tag from stdin, ordered numerically (2026.12.10 after 2026.12.9).
newest_release() { grep -E "$RELEASE_RE" | sort -t. -k1,1n -k2,2n -k3,3n | tail -1 || true; }

trim() { local v="$1"; v="${v#"${v%%[![:space:]]*}"}"; v="${v%"${v##*[![:space:]]}"}"; v="${v%\"}"; v="${v#\"}"; printf '%s' "$v"; }

load_config() {
  [[ -f "$CONFIG" ]] || fail "No $CONFIG yet. See apple/README.md → TestFlight."
  TEAM_ID="" ASC_KEY_ID="" ASC_ISSUER_ID="" ASC_KEY_PATH=""
  local key value
  while IFS='=' read -r key value || [[ -n "$key" ]]; do
    key="$(trim "$key")"
    case "$key" in ''|\#*) continue ;; esac
    value="$(trim "$value")"
    case "$key" in
      TEAM_ID|ASC_KEY_ID|ASC_ISSUER_ID|ASC_KEY_PATH) printf -v "$key" '%s' "$value" ;;
      *) fail "Unknown setting \"$key\" in $CONFIG" ;;
    esac
  done < "$CONFIG"
  [[ -n "$ASC_KEY_PATH" ]] || ASC_KEY_PATH="$HOME/.config/vidi/AuthKey_$ASC_KEY_ID.p8"
  ASC_KEY_PATH="${ASC_KEY_PATH/#\~/$HOME}"
  local missing=""
  [[ -n "$TEAM_ID" ]] || missing="$missing TEAM_ID"
  [[ -n "$ASC_KEY_ID" ]] || missing="$missing ASC_KEY_ID"
  [[ -n "$ASC_ISSUER_ID" ]] || missing="$missing ASC_ISSUER_ID"
  [[ -z "$missing" ]] || fail "Set$missing in $CONFIG. See apple/README.md → TestFlight."
  [[ -f "$ASC_KEY_PATH" ]] || fail "API key not found at $ASC_KEY_PATH"
  case "$(stat -f %Lp "$ASC_KEY_PATH")" in
    600|400) ;;
    *) fail "$ASC_KEY_PATH can be read by other users. Run: chmod 600 \"$ASC_KEY_PATH\"" ;;
  esac
}

# --- upload: archive and upload this checkout -------------------------------

upload() {
  # Xcode's export runs /usr/bin/rsync, which starts its other end from PATH. A newer
  # rsync from Homebrew there rejects Apple's options ("Copy failed"), so put the
  # system tools first, as launchd does.
  export PATH="/usr/bin:/bin:/usr/sbin:/sbin:$PATH"
  cd "$REPO"
  local version
  version="$(git tag --points-at HEAD | newest_release)"
  [[ -n "$version" ]] || fail "This checkout is not on a release tag (year.month.N)."
  [[ -z "$(git status --porcelain --untracked-files=no)" ]] || fail "This checkout has uncommitted changes. Upload only clean releases."
  load_config

  # Global, not local: the EXIT trap runs after this function has returned.
  WORK="$(mktemp -d "${TMPDIR:-/tmp}/vidi-testflight.XXXXXX")"
  trap 'rm -rf "$WORK"' EXIT
  local auth=(-allowProvisioningUpdates -authenticationKeyPath "$ASC_KEY_PATH"
              -authenticationKeyID "$ASC_KEY_ID" -authenticationKeyIssuerID "$ASC_ISSUER_ID")

  # Builds may go to internal and external (invited by email) testers.
  cat > "$WORK/export.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>method</key><string>app-store-connect</string>
  <key>destination</key><string>upload</string>
  <key>teamID</key><string>$TEAM_ID</string>
  <key>signingStyle</key><string>automatic</string>
  <key>manageAppVersionAndBuildNumber</key><false/>
  <key>testFlightInternalTestingOnly</key><false/>
  <key>uploadSymbols</key><true/>
</dict></plist>
EOF

  local app dir scheme platform
  for app in "iOS Vidi iOS" "tvOS VidiTV tvOS"; do
    read -r dir scheme platform <<< "$app"
    say "Archiving $scheme $version"
    xcodebuild archive -quiet -project "apple/$dir/$scheme.xcodeproj" -scheme "$scheme" \
      -configuration Release -destination "generic/platform=$platform" \
      -archivePath "$WORK/$scheme.xcarchive" \
      DEVELOPMENT_TEAM="$TEAM_ID" MARKETING_VERSION="$version" CURRENT_PROJECT_VERSION="$version" \
      "${auth[@]}"
    say "Uploading $scheme $version"
    xcodebuild -exportArchive -quiet -archivePath "$WORK/$scheme.xcarchive" \
      -exportOptionsPlist "$WORK/export.plist" -exportPath "$WORK/$scheme-export" "${auth[@]}"
  done
  say "✓ Uploaded Vidi $version for Apple TV and iPhone. TestFlight shows it once Apple has processed it."
}

# --- check: what launchd runs -----------------------------------------------

check() {
  mkdir -p "$STATE_DIR"
  if ! mkdir "$STATE_DIR/lock" 2>/dev/null; then
    say "Another check is still running."
    return 0
  fi
  trap 'rmdir "$STATE_DIR/lock"' EXIT
  if [[ ! -f "$CONFIG" ]]; then
    say "Not set up yet: $CONFIG is missing."
    return 0
  fi

  local clone="$STATE_DIR/repo"
  if [[ ! -d "$clone/.git" ]]; then
    git clone --quiet "$(git -C "$REPO" remote get-url origin)" "$clone"
  fi
  git -C "$clone" fetch --quiet --force --prune --prune-tags --tags origin

  local latest checked uploaded
  latest="$(git -C "$clone" tag --list | newest_release)"
  [[ -n "$latest" ]] || return 0
  checked="$(cat "$STATE_DIR/last-checked" 2>/dev/null || true)"
  [[ "$latest" != "$checked" ]] || return 0
  uploaded="$(cat "$STATE_DIR/last-uploaded" 2>/dev/null || true)"

  git -C "$clone" checkout --quiet --force "$latest"
  git -C "$clone" clean --quiet -fdx
  if [[ ! -f "$clone/apple/testflight.sh" ]]; then
    say "$latest predates TestFlight uploads; skipping it."
  elif [[ -n "$uploaded" ]] && ! upload_is_old &&
       git -C "$clone" diff --quiet "$uploaded" "$latest" -- apple/ 2>/dev/null; then
    say "$latest has no app changes since $uploaded; skipping it."
  else
    if upload_is_old; then
      say "New release $latest; uploading it, because the last upload is over 60 days old."
    else
      say "New release $latest; uploading it."
    fi
    # The release's own copy of this script builds it, so each release builds the way it was written.
    if /bin/bash "$clone/apple/testflight.sh" upload; then
      echo "$latest" > "$STATE_DIR/last-uploaded"
      notify "Vidi $latest is uploaded to TestFlight."
    else
      say "✗ Uploading $latest failed. Fix the problem, then run: apple/testflight.sh retry"
      notify "Uploading Vidi $latest failed. See ~/Library/Logs/vidi-testflight.log"
    fi
  fi
  # Each release is tried once; 'retry' tries it again.
  echo "$latest" > "$STATE_DIR/last-checked"
}

# --- install, status, retry, uninstall --------------------------------------

xml_escape() { printf '%s' "$1" | sed -e 's/&/\&amp;/g' -e 's/</\&lt;/g' -e 's/>/\&gt;/g'; }

write_plist() {
  cat <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>$LABEL</string>
  <key>ProgramArguments</key><array>
    <string>/bin/bash</string>
    <string>$(xml_escape "$REPO/apple/testflight.sh")</string>
    <string>check</string>
  </array>
  <key>StartInterval</key><integer>900</integer>
  <key>RunAtLoad</key><true/>
  <key>StandardOutPath</key><string>$(xml_escape "$LOG")</string>
  <key>StandardErrorPath</key><string>$(xml_escape "$LOG")</string>
  <key>EnvironmentVariables</key><dict>
    <key>PATH</key><string>/usr/bin:/bin:/usr/sbin:/sbin</string>
  </dict>
</dict></plist>
EOF
}

install_agent() {
  load_config
  mkdir -p "$(dirname "$PLIST")" "$(dirname "$LOG")"
  write_plist > "$PLIST"
  plutil -lint -s "$PLIST"
  launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
  launchctl bootstrap "gui/$(id -u)" "$PLIST"
  say "Checking for new Vidi releases every 15 minutes while you're logged in."
  say "The first check runs now. Log: $LOG"
}

uninstall_agent() {
  launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
  rm -f "$PLIST"
  say "Stopped checking for new releases. Upload state is kept in $STATE_DIR."
}

status() {
  if launchctl print "gui/$(id -u)/$LABEL" >/dev/null 2>&1; then
    echo "Checking:      on, every 15 minutes"
  else
    echo "Checking:      off (run: apple/testflight.sh install)"
  fi
  echo "Last uploaded: $(cat "$STATE_DIR/last-uploaded" 2>/dev/null || echo none)"
  echo "Last checked:  $(cat "$STATE_DIR/last-checked" 2>/dev/null || echo none)"
  echo "Log:           $LOG"
  [[ -f "$LOG" ]] && tail -n 5 "$LOG" | sed 's/^/  /'
  return 0
}

retry() {
  rm -f "$STATE_DIR/last-checked"
  check
}

main() {
  case "${1:-}" in
    upload) upload ;;
    check) check ;;
    install) install_agent ;;
    uninstall) uninstall_agent ;;
    status) status ;;
    retry) retry ;;
    -h|--help|"") sed -n '2,22p' "$0" | sed 's/^# \{0,1\}//' ;;
    *) fail "Unknown command: $1 (try --help)" ;;
  esac
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then main "$@"; fi
