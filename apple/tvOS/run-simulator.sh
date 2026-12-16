#!/usr/bin/env bash
# Build Vidi for Apple TV, run it in the tvOS simulator and connect it to your
# Vidi. Asks for the server address once, and for a device token only when the
# server uses sign-in and no working token is saved.
#
#   apple/tvOS/run-simulator.sh                      # build, install, launch
#   apple/tvOS/run-simulator.sh --server <address>   # use (and remember) another Vidi
#   apple/tvOS/run-simulator.sh --reset-token        # forget the saved token and ask again
#
# Environment:
#   VIDI_SERVER      Vidi address for this run (overrides the remembered one)
#   VIDI_SIM_DEVICE  Simulator name (default "Apple TV 4K (4th generation)")
#
# The address is remembered in ~/.config/vidi/tvos-server. A token comes from
# Vidi on the web (Settings → Apple TV and other devices); it is kept in this
# Mac's login Keychain (service "vidi-tv-token", account = server host) and
# handed to the Debug build through the launch environment, which stores it in
# the app's own Keychain. It is never printed or put on a command line.
set -euo pipefail

SERVER_FILE="$HOME/.config/vidi/tvos-server"
DEVICE_NAME="${VIDI_SIM_DEVICE:-Apple TV 4K (4th generation)}"
BUNDLE_ID="fi.kivivuori.vidi"
KEYCHAIN_SERVICE="vidi-tv-token"
TV_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUILD_DIR="${TMPDIR:-/tmp}/vidi-tv-build"
APP="$BUILD_DIR/Debug-appletvsimulator/VidiTV.app"

step() { printf '\033[1m▸ %s\033[0m\n' "$*"; }
fail() { printf '\033[31m✗ %s\033[0m\n' "$*" >&2; exit 1; }

# "vidi.example.com" → "https://vidi.example.com", without a trailing slash.
normalize_server() {
  local s; s="$(printf '%s' "$1" | tr -d '[:space:]')"
  s="${s%/}"
  [[ -z "$s" || "$s" == *"://"* ]] || s="https://$s"
  printf '%s' "$s"
}

reset_token=0
SERVER="${VIDI_SERVER:-}"
while [[ $# -gt 0 ]]; do
  case "$1" in
    --reset-token) reset_token=1 ;;
    --server) [[ -n "${2:-}" ]] || fail "--server needs an address"; SERVER="$2"; mkdir -p "$(dirname "$SERVER_FILE")"; normalize_server "$2" > "$SERVER_FILE"; shift ;;
    -h|--help) sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) fail "Unknown option: $1 (try --help)" ;;
  esac
  shift
done

if [[ -z "$SERVER" && -s "$SERVER_FILE" ]]; then SERVER="$(cat "$SERVER_FILE")"; fi
if [[ -z "$SERVER" ]]; then
  [[ -t 0 ]] || fail "No Vidi address yet. Run: apple/tvOS/run-simulator.sh --server <address>"
  read -r -p "Vidi address (e.g. https://vidi.example.com): " SERVER
  [[ -n "$SERVER" ]] || fail "A Vidi address is needed."
  mkdir -p "$(dirname "$SERVER_FILE")"; normalize_server "$SERVER" > "$SERVER_FILE"
fi
SERVER="$(normalize_server "$SERVER")"
HOST="$(printf '%s' "$SERVER" | sed -E 's#^[a-z]+://##; s#[/:].*##')"

# --- token helpers -----------------------------------------------------------

saved_token() { security find-generic-password -s "$KEYCHAIN_SERVICE" -a "$HOST" -w 2>/dev/null || true; }

save_token() {
  # Fed through stdin so the token never appears in a process list.
  printf 'add-generic-password -U -s %s -a %s -l "Vidi tvOS token (%s)" -w %s\n' \
    "$KEYCHAIN_SERVICE" "$HOST" "$HOST" "$1" | security -i >/dev/null
}

forget_token() { security delete-generic-password -s "$KEYCHAIN_SERVICE" -a "$HOST" >/dev/null 2>&1 || true; }

# Strips whitespace, quotes and a "Bearer " prefix, like the app does.
normalize() {
  local t
  t="$(printf '%s' "$1" | tr -d '[:space:]"'"'")"
  t="${t#Bearer}"; t="${t#bearer}"
  printf '%s' "$t"
}

# Prints the HTTP status for /api/items with the token, or with none if empty
# (000 = server unreachable). Redirects are not followed: a sign-in page is not Vidi.
check_token() {
  if [[ -z "$1" ]]; then
    curl -s -o /dev/null -w '%{http_code}' --max-time 15 "$SERVER/api/items" || true
  else
    printf 'Authorization: Bearer %s\n' "$1" |
      curl -s -o /dev/null -w '%{http_code}' --max-time 15 -H @- "$SERVER/api/items" || true
  fi
}

ask_token() {
  local t status
  [[ -t 0 ]] || fail "A Vidi machine token is needed. Run this script in a terminal so it can ask for it."
  while true; do
    echo "Paste a Vidi device token for $HOST (input is hidden), then press Return."
    echo "Create one in Vidi on the web: Settings → Apple TV and other devices → Create token."
    IFS= read -r -s -p "Token: " t; echo
    t="$(normalize "$t")"
    if [[ -z "$t" ]]; then echo "Nothing was pasted."; continue; fi
    if [[ "$(printf '%s' "$t" | tr -cd . | wc -c | tr -d ' ')" != 2 ]]; then
      echo "That doesn't look like a token (a token has exactly two dots). Copy only the token and try again."; continue
    fi
    status="$(check_token "$t")"
    case "$status" in
      200) save_token "$t"; TOKEN="$t"; echo "Token accepted and saved in your login Keychain."; return ;;
      000) fail "Couldn't reach $SERVER to check the token. Check the connection and try again." ;;
      401) echo "Vidi rejected that token (HTTP 401). Check that you copied the right one." ;;
      *)   echo "Vidi answered HTTP $status. Try again, or check the server." ;;
    esac
  done
}

# --- token -------------------------------------------------------------------

step "Connecting to $SERVER"
(( reset_token )) && forget_token
TOKEN="$(saved_token)"
open_status="$(check_token "")"
if [[ "$open_status" == 200 ]]; then
  echo "This Vidi has no sign-in, so no token is needed."
  TOKEN=""
elif [[ "$open_status" == 000 ]]; then
  [[ -n "$TOKEN" ]] || fail "Couldn't reach $SERVER. Check the address (include http:// for a local Vidi) and the connection."
  echo "Couldn't reach $SERVER; using the saved token anyway."
elif [[ "$open_status" == 3* ]]; then
  fail "$SERVER redirects (probably to a sign-in page). Use an address that reaches Vidi directly, e.g. --server <address>."
elif [[ -z "$TOKEN" ]]; then
  ask_token
else
  status="$(check_token "$TOKEN")"
  case "$status" in
    200) echo "Saved token works." ;;
    401) echo "The saved token was rejected (expired or replaced)."; forget_token; ask_token ;;
    000) echo "Couldn't reach $SERVER; using the saved token anyway." ;;
    *)   echo "Vidi answered HTTP $status; using the saved token anyway." ;;
  esac
fi

# --- simulator ---------------------------------------------------------------

step "Finding the \"$DEVICE_NAME\" simulator"
if ! xcrun simctl list runtimes | grep -q 'tvOS'; then
  echo "No tvOS simulator runtime is installed (a few GB download)."
  read -r -p "Download it now? [y/N] " answer
  [[ "$answer" =~ ^[Yy]$ ]] || fail "A tvOS runtime is needed: xcodebuild -downloadPlatform tvOS"
  xcodebuild -downloadPlatform tvOS
fi

UDID="$(xcrun simctl list devices available -j | DEVICE_NAME="$DEVICE_NAME" python3 -c '
import json, os, sys
name = os.environ["DEVICE_NAME"]
for runtime, devices in sorted(json.load(sys.stdin)["devices"].items(), reverse=True):
    if "tvOS" in runtime:
        for d in devices:
            if d["name"] == name:
                print(d["udid"]); sys.exit()
')"
if [[ -z "$UDID" ]]; then
  RUNTIME="$(xcrun simctl list runtimes | grep tvOS | tail -1 | grep -oE 'com\.apple\.CoreSimulator\.SimRuntime\.tvOS-[0-9-]+')"
  DEVICE_TYPE="$(xcrun simctl list devicetypes | grep -F "$DEVICE_NAME (" | head -1 | grep -oE 'com\.apple\.CoreSimulator\.SimDeviceType\.[A-Za-z0-9.-]+')"
  [[ -n "$RUNTIME" && -n "$DEVICE_TYPE" ]] || fail "No simulator named \"$DEVICE_NAME\" and couldn't create one."
  echo "Creating it."
  UDID="$(xcrun simctl create "$DEVICE_NAME" "$DEVICE_TYPE" "$RUNTIME")"
fi
xcrun simctl boot "$UDID" 2>/dev/null || true
xcrun simctl bootstatus "$UDID" -b >/dev/null

# --- build, install, launch --------------------------------------------------

step "Building VidiTV"
# Keep the ad-hoc signature: an unsigned build can't use the Keychain (-34018).
xcodebuild -quiet -project "$TV_DIR/VidiTV.xcodeproj" -target VidiTV -sdk appletvsimulator \
  -configuration Debug CODE_SIGN_IDENTITY=- SYMROOT="$BUILD_DIR" build

step "Installing and launching"
xcrun simctl install "$UDID" "$APP"
xcrun simctl terminate "$UDID" "$BUNDLE_ID" >/dev/null 2>&1 || true
SIMCTL_CHILD_VIDI_TOKEN="$TOKEN" xcrun simctl launch "$UDID" "$BUNDLE_ID" -vidiServerURL "$SERVER" >/dev/null
unset TOKEN

DEV="$(xcode-select -p)"
for viewer in "$DEV/../Applications/DeviceHub.app" "$DEV/Applications/Simulator.app"; do
  if [[ -d "$viewer" ]]; then open -a "$viewer"; break; fi
done

echo "Vidi is running on $DEVICE_NAME against $SERVER."
