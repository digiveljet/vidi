# Vidi tvOS — initial client

A first native SwiftUI client for Vidi on Apple TV.

## What works

Styled after the web app and DESIGN.md: the night ladder, Archivo (bundled variable font, OFL) with its width axis, hairlines, ink-filled "on" states and no accent colour.

- **Library:** Watch next rail (poster, title, meta, Finnish streaming logos), title index filter pills (All, Movies, Series and the four statuses) and the poster grid with Vidi's artwork tags (Movie/TV, Coming, Watch next, status, rating) and IMDb/RT/MC scores.
- **Title page** (select any poster): poster and scores, meta, plot and credits; Trailer (opens the YouTube app), Watch next toggle and My rating; My Vidi status; Episodes for series (seasons, progress line, mark episodes or a whole season seen; a series becomes Watched when every episode is seen); Where to watch (stream/borrow, rent, other countries via VPN); More like this with a preview and Add to library.
- **Long-press** a poster or Watch next card to mark it watched or change Watch next.
- **Search** across titles, genres, directors and actors.
- **No built-in server:** the first launch asks for the person's own Vidi address and, if that Vidi uses sign-in, a device token. Both are saved only after the server answers. HTTPS is required, except for servers on the local network.
- Device tokens (`Authorization: Bearer`) are created and revoked in Vidi on the web (Settings → Apple TV and other devices) and kept in the tvOS Keychain. **Disconnect this Apple TV** in Settings forgets both.

## Shared code

Models and the API client, the Keychain, title-page data, the palette and Archivo loading, artwork loading and the bundled font live in [`apple/AppleShared/`](../AppleShared), which this project shares with the iPhone and iPad app in [`apple/iOS/`](../iOS). Both apps compile those files directly; there is no framework.

## Build and install

Step-by-step guide for a real Apple TV (pairing, signing, the token) and for sharing the app: **[apple/tvOS/INSTALL.md](INSTALL.md)**.

Open `VidiTV.xcodeproj` in Xcode, set your Apple Developer Team and bundle identifier, select an Apple TV target, then Run. Never embed a token in the source or commit it.

## App icon and Top Shelf

The layered app icon and the static Top Shelf images live in `VidiTV/Assets.xcassets`: the Vidi mark in ink on the night ground (DESIGN.md), on its own parallax layer above the ground. The middle layer is intentionally empty. The iPhone icon, including its iOS 18 tinted variant, comes from the same source. Regenerate them all with `apple/Tools/brand/render.mjs` (see the comment at the top; it needs Node and the `playwright` package).

### Watch next on the Top Shelf

The `VidiTopShelf` extension fills Vidi's row on the Apple TV home screen with your Watch next posters, newest first. Selecting a poster opens that title in Vidi through `vidi://title/<id>`. The app asks tvOS to refresh the row whenever Watch next changes. When there is nothing to show (Watch next is empty, the Apple TV isn't connected yet, or the server can't be reached), tvOS shows the static Top Shelf image instead.

The extension reads the server address and device token from the keychain, which it shares with the app through the `keychain-access-groups` entitlement (`<team>.fi.kivivuori.vidi`). This needs no App Group or other portal setup. tvOS downloads the poster images without Vidi's token, so posters you uploaded to Vidi yourself aren't shown there; those titles show their name only.

## Run in the simulator

```sh
apple/tvOS/run-simulator.sh
```

The script builds the app, boots the Apple TV simulator (offering to download the tvOS runtime if it is missing), installs and launches Vidi, and opens Device Hub. The first run asks for your Vidi address and remembers it in `~/.config/vidi/tvos-server`. It asks for a device token only when the server uses sign-in and no working token is saved in your login Keychain; the token is checked against the server, never printed, and handed to the app through the launch environment.

- `--server <address>` switches to (and remembers) another Vidi; `VIDI_SERVER=http://127.0.0.1:8794` uses one for a single run, e.g. a local backend started with `go run ./backend`.
- `--reset-token` forgets the saved token. `VIDI_SIM_DEVICE` picks another simulator.

Build manually with an ad-hoc signature (`CODE_SIGN_IDENTITY=-`): an unsigned build (`CODE_SIGNING_ALLOWED=NO`) has no application identifier, so the Keychain rejects it (OSStatus -34018) and the token is lost on relaunch. Debug builds also accept `-vidiInitialTab search|settings`, `-vidiOpenItem <id>` (open a title page) and `-vidiScrollTo grid|episodes|watch|similar` for checking layouts from the command line.

## Connect to a Vidi

On a real Apple TV the first launch asks for the server and token; see [INSTALL.md](INSTALL.md#4-connect-to-your-vidi-once). Tokens come from Vidi on the web: **Settings → Apple TV and other devices → Create token**. In the simulator, `apple/tvOS/run-simulator.sh` asks for them.

Poster paths that Vidi serves itself (`/posters/...`) are fetched with the bearer token; posters on other hosts such as TMDB are fetched without it.

