#!/usr/bin/env bash
# Build Vidi for iPhone, run it in the iOS simulator and connect it to your
# Vidi. Asks for the server address once, and for a device token only when the
# server uses sign-in and no working token is saved.
#
#   apple/iOS/run-simulator.sh                       # build, install, launch
#   apple/iOS/run-simulator.sh --server <address>    # use (and remember) another Vidi
#   apple/iOS/run-simulator.sh --reset-token         # forget the saved token and ask again
#   apple/iOS/run-simulator.sh -- -vidiOpenItem 12   # extra launch arguments for the app (Debug)
#
# Environment:
#   VIDI_SERVER      Vidi address for this run (overrides the remembered one)
#   VIDI_SIM_DEVICE  Simulator name (default: the newest "iPhone … Pro" simulator)
#
# The address is shared with apple/tvOS/run-simulator.sh (~/.config/vidi/tvos-server).
# A token comes from Vidi on the web (Settings → Apple TV and other devices); it
# is kept in this Mac's login Keychain (service "vidi-ios-token", account =
# server host; the Apple TV simulator's token is reused if there is none) and
# handed to the Debug build through the launch environment, which stores it in
# the app's own Keychain. It is never printed or put on a command line.
set -euo pipefail

SERVER_FILE="$HOME/.config/vidi/tvos-server"
DEVICE_NAME="${VIDI_SIM_DEVICE:-}"
BUNDLE_ID="fi.kivivuori.vidi"
KEYCHAIN_SERVICE="vidi-ios-token"
TV_KEYCHAIN_SERVICE="vidi-tv-token"
IOS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUILD_DIR="${TMPDIR:-/tmp}/vidi-ios-build"
APP="$BUILD_DIR/Debug-iphonesimulator/Vidi.app"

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
APP_ARGS=()
SERVER="${VIDI_SERVER:-}"
while [[ $# -gt 0 ]]; do
  case "$1" in
    --reset-token) reset_token=1 ;;
    --server) [[ -n "${2:-}" ]] || fail "--server needs an address"; SERVER="$2"; mkdir -p "$(dirname "$SERVER_FILE")"; normalize_server "$2" > "$SERVER_FILE"; shift ;;
    --) shift; APP_ARGS=("$@"); break ;;
    -h|--help) sed -n '2,22p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) fail "Unknown option: $1 (try --help)" ;;
  esac
  shift
done

if [[ -z "$SERVER" && -s "$SERVER_FILE" ]]; then SERVER="$(cat "$SERVER_FILE")"; fi
if [[ -z "$SERVER" ]]; then
  [[ -t 0 ]] || fail "No Vidi address yet. Run: apple/iOS/run-simulator.sh --server <address>"
  read -r -p "Vidi address (e.g. https://vidi.example.com): " SERVER
  [[ -n "$SERVER" ]] || fail "A Vidi address is needed."
  mkdir -p "$(dirname "$SERVER_FILE")"; normalize_server "$SERVER" > "$SERVER_FILE"
fi
SERVER="$(normalize_server "$SERVER")"
HOST="$(printf '%s' "$SERVER" | sed -E 's#^[a-z]+://##; s#[/:].*##')"

# --- token helpers -----------------------------------------------------------

saved_token() {
  security find-generic-password -s "$KEYCHAIN_SERVICE" -a "$HOST" -w 2>/dev/null ||
    security find-generic-password -s "$TV_KEYCHAIN_SERVICE" -a "$HOST" -w 2>/dev/null || true
}

save_token() {
  # Fed through stdin so the token never appears in a process list.
  printf 'add-generic-password -U -s %s -a %s -l "Vidi iOS token (%s)" -w %s\n' \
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

step "Finding an iPhone simulator"
# The named simulator, or else the newest iPhone "Pro" (then any iPhone) on the newest iOS runtime.
UDID="$(xcrun simctl list devices available -j | DEVICE_NAME="$DEVICE_NAME" python3 -c '
import json, os, sys
name = os.environ["DEVICE_NAME"]
runtimes = sorted(((r, d) for r, d in json.load(sys.stdin)["devices"].items() if ".iOS-" in r), reverse=True)
for want in ([lambda d: d["name"] == name] if name else [lambda d: d["name"].startswith("iPhone") and d["name"].endswith(" Pro"), lambda d: d["name"].startswith("iPhone")]):
    for runtime, devices in runtimes:
        for d in sorted(devices, key=lambda d: d["name"]):
            if want(d):
                print(d["udid"]); sys.exit()
')"
[[ -n "$UDID" ]] || fail "No ${DEVICE_NAME:-iPhone} simulator found. Add one in Xcode → Window → Devices and Simulators."
DEVICE_NAME="$(xcrun simctl list devices -j | UDID="$UDID" python3 -c 'import json,os,sys; print(next(d["name"] for ds in json.load(sys.stdin)["devices"].values() for d in ds if d["udid"]==os.environ["UDID"]))')"
echo "Using $DEVICE_NAME."
xcrun simctl boot "$UDID" 2>/dev/null || true
xcrun simctl bootstatus "$UDID" -b >/dev/null

# --- build, install, launch --------------------------------------------------

step "Building Vidi for iOS"
# Keep the ad-hoc signature: an unsigned build can't use the Keychain (-34018).
xcodebuild -quiet -project "$IOS_DIR/Vidi.xcodeproj" -target Vidi -sdk iphonesimulator \
  -configuration Debug CODE_SIGN_IDENTITY=- SYMROOT="$BUILD_DIR" build

step "Installing and launching"
xcrun simctl install "$UDID" "$APP"
xcrun simctl terminate "$UDID" "$BUNDLE_ID" >/dev/null 2>&1 || true
SIMCTL_CHILD_VIDI_TOKEN="$TOKEN" xcrun simctl launch "$UDID" "$BUNDLE_ID" -vidiServerURL "$SERVER" ${APP_ARGS[@]+"${APP_ARGS[@]}"} >/dev/null
unset TOKEN

DEV="$(xcode-select -p)"
for viewer in "$DEV/../Applications/DeviceHub.app" "$DEV/Applications/Simulator.app"; do
  if [[ -d "$viewer" ]]; then open -a "$viewer"; break; fi
done

echo "Vidi is running on $DEVICE_NAME against $SERVER."
