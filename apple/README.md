# Vidi for Apple devices

Native SwiftUI clients for a Vidi server. They talk to the same HTTP API as the web app.

**To just use them, join the public beta: [testflight.apple.com/join/35QjmVm1](https://testflight.apple.com/join/35QjmVm1)**. One invite covers Apple TV, iPhone and iPad; see [the main README](../README.md#-apple-tv-iphone-and-ipad) for how to connect. The rest of this page is for building the apps and running your own TestFlight uploads.

| Folder | What it is | Start here |
|---|---|---|
| [`tvOS/`](tvOS) | Apple TV app (tvOS 17 or later) | [README.md](tvOS/README.md) · [INSTALL.md](tvOS/INSTALL.md) |
| [`iOS/`](iOS) | iPhone app, which also runs on iPad (iOS 17 or later) | [README.md](iOS/README.md) |
| [`AppleShared/`](AppleShared) | Models, API client, Keychain, palette and font used by both apps | [README.md](AppleShared/README.md) |

<p>
  <img src="../docs/screenshots/tvos-library.webp" alt="The library on Apple TV" width="62%">
  &nbsp;
  <img src="../docs/screenshots/ios-library.webp" alt="The library on iPhone" width="16%">
</p>

Each app has its own Xcode project and a `run-simulator.sh` that builds it and launches it in the simulator.
If your Vidi uses sign-in, create a device token in Vidi on the web (**Settings → Apple TV and other devices**); see [docs/sso.md](../docs/sso.md#device-tokens-apple-tv).

## TestFlight

Both apps are one App Store Connect app (`fi.kivivuori.vidi`, for iOS and tvOS), so one TestFlight invite covers Apple TV, iPhone and iPad. A Mac uploads them automatically: [`testflight.sh`](testflight.sh) checks for new Vidi releases every 15 minutes and uploads both apps when a release changes something under `apple/`. It also uploads when the last upload is over 60 days old, so builds never reach TestFlight's 90-day expiry. The release number is the app's version and build number, such as `2026.12.4`. Builds can go to internal testers (your App Store Connect team) and to external testers, invited by email or through a public link. Vidi's own public link is [https://testflight.apple.com/join/35QjmVm1](https://testflight.apple.com/join/35QjmVm1).

### One-time setup

You need a paid Apple Developer Program membership.

1. **Register the bundle ID.** In [Certificates, Identifiers & Profiles → Identifiers](https://developer.apple.com/account/resources/identifiers/list), make sure the App ID `fi.kivivuori.vidi` exists. Add it if it doesn't.
2. **Create the app.** In [App Store Connect](https://appstoreconnect.apple.com) → **Apps → + → New App**, tick **iOS** and **tvOS**, choose `fi.kivivuori.vidi`, and use the SKU `vidi`. The name must be unique on the App Store, so plain "Vidi" may be taken. The name under the icon stays "Vidi" either way.
3. **Add testers.** In the app's **TestFlight** tab → **Internal Testing → +**, create a group for yourself and your team. For anyone else, use **External Testing → +**: create a group, add testers by email, and fill in **Test Information** (a feedback email and **Beta App Review Information**: a test Vidi address and a device token so the reviewer can connect). The first build sent to an external group waits for Beta App Review, usually about a day.
4. **Create an API key.** In **Users and Access → Integrations → App Store Connect API → Team Keys → +**, choose **Admin** access, which Xcode needs to create the signing certificate and profiles for you. Download the key; Apple offers it only once. Save it as `~/.config/vidi/AuthKey_<KEY ID>.p8` and run `chmod 600` on it.
5. **Fill in `~/.config/vidi/testflight.env`:**
   ```dotenv
   TEAM_ID=24AW8HKCYP
   ASC_KEY_ID=<KEY ID from step 4>
   ASC_ISSUER_ID=<Issuer ID, shown above the keys list>
   ```
6. **Start checking:**
   ```bash
   apple/testflight.sh install
   ```
   The first check runs at once and uploads the newest release. Releases made before this script existed are skipped.

### Day to day

There is nothing to do: push to `main`, and once the release is tagged your Mac uploads it within 15 minutes, as long as you're logged in. A notification tells you when an upload finishes or fails. Apple then needs a few minutes to process the build before testers see it.

```bash
apple/testflight.sh status      # last upload, whether checking is on, recent log lines
apple/testflight.sh retry       # try the newest release again after fixing a failed upload
apple/testflight.sh uninstall   # stop checking
```

The full log is in `~/Library/Logs/vidi-testflight.log`.
