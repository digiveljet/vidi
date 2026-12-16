# Install Vidi on an Apple TV

**Just want the app?** Join the [public TestFlight beta](https://testflight.apple.com/join/35QjmVm1): install TestFlight on the Apple TV, accept the invite on your iPhone, iPad or Mac with the same Apple Account, then install Vidi from TestFlight on the Apple TV. No Mac or Xcode needed.

This guide builds it yourself instead. Vidi for Apple TV is installed from Xcode over your local network. Pairing and installing need the Mac and the Apple TV on the same network. Afterwards the app works anywhere your Vidi server can be reached.

To try it without an Apple TV, run it in the simulator instead: `apple/tvOS/run-simulator.sh` (see [README.md](README.md)).

## What you need

- A Mac with Xcode (the full app, not just the command-line tools).
- An Apple TV (4th generation / Apple TV HD or newer) on the same network as the Mac. Not a guest network or a separate VLAN.
- An Apple ID added to Xcode (**Xcode → Settings → Accounts**).
  - A **free Apple ID** should be enough: the app runs for **7 days**, then you install it again from Xcode. If Xcode refuses to sign for Apple TV with a free account, a paid membership is needed.
  - With a **paid Apple Developer Program** membership (99 USD/year), an install lasts **a year**.
- Your Vidi server's address, reachable from the Apple TV. If your Vidi uses sign-in (`SSO_ENABLED=1`), the address must reach Vidi directly, not through the sign-in page; see [docs/sso.md](../../docs/sso.md#device-tokens-apple-tv).

## 1. Pair the Apple TV with Xcode (once)

1. On the Apple TV, open **Settings → Remotes and Devices → Remote App and Devices** and leave the screen open.
2. On the Mac, open **Device Hub** (Xcode 27; in older Xcode it's **Window → Devices and Simulators**). The Apple TV appears as a device you can pair.
3. Select it, choose **Pair**, and type the code the Apple TV shows into the Mac.
4. If the Apple TV asks you to turn on **Developer Mode**, allow it and let it restart.

## 2. Set up signing (once)

1. Open the project: `open apple/tvOS/VidiTV.xcodeproj`
2. Select the **VidiTV** target → **Signing & Capabilities** → choose your **Team**.
3. If Xcode says the bundle identifier is not available, change `fi.kivivuori.vidi` to something unique, such as `fi.kivivuori.vidi.yourname`.

Choosing a team writes the team ID into `project.pbxproj`. That is normal to commit.

## 3. Install

1. In the Xcode toolbar, set the run destination to **your Apple TV** (not a simulator).
2. Press **⌘R**. The first install over Wi-Fi takes a minute or two. Vidi then opens on the TV and its icon stays on the Home screen.

The app stays installed after you quit Xcode. Run it again from Xcode to update it, or to renew it after 7 days with a free Apple ID.

## 4. Connect to your Vidi (once)

On first launch Vidi asks for your server. There is no built-in server.

1. **If your Vidi uses sign-in**, create a device token: open Vidi in a browser, go to **Settings → Apple TV and other devices**, name the device (for example "Living room Apple TV") and choose **Create token**. Copy it; it is shown only once. With Universal Clipboard the copy is also on your iPhone.
2. On the Apple TV, enter the **Vidi address**, for example `https://vidi-tv.example.com`.
3. Select **Device token**. Your iPhone shows a **Keyboard Input** notification for the Apple TV: open it and paste. Leave the field empty if your Vidi has no sign-in.
4. Choose **Connect**. Vidi saves the address and token only once the server answers.

The token is stored in the Apple TV's Keychain and survives app updates. It works for a year. To replace it, create a new one and enter it in the app's **Settings**. If an Apple TV is lost or given away, **revoke** its token in Vidi's Settings; **Disconnect this Apple TV** in the app forgets the server and token on the device itself.

## Troubleshooting

| Problem | Fix |
| --- | --- |
| The Apple TV doesn't appear in Device Hub | Wake it (press a remote button), check both are on the same network, and reopen **Remote App and Devices** on the TV. If it still doesn't appear, pair from Terminal: `xcrun devicectl manage pair --device "<Apple TV name>"`, then type the code the TV shows. A VPN on the Mac (for example Tailscale) can also hide it; turn the VPN off while pairing. |
| Signing says "Your team has no devices from which to generate a provisioning profile" | The Apple TV isn't registered to your team yet. Pick it as the run destination and press **⌘R**; Xcode registers it and creates the profile. Then choose **Try Again**. |
| "Untrusted developer" or the app won't open | With a free Apple ID the install expired after 7 days. Run it again from Xcode. |
| "This Vidi uses sign-in, so this Apple TV needs a device token" | Create one in Vidi's Settings (step 4) and paste it. |
| "Vidi rejected this token" | It was revoked, expired or mistyped. Create a new token in Vidi's Settings. |
| "That address answered, but not like Vidi" | The address leads to a sign-in page. Use one that reaches Vidi directly. |
| "Couldn't reach …" | Check the address, and that the Apple TV can reach it (for a local server, use `http://` and the Mac's local address). |
| Trailer says "Install the YouTube app" | Install YouTube from the App Store on the Apple TV. |

## Sharing Vidi with other people

Vidi is self-hosted: every household runs its own Vidi server, and the Apple TV app connects to whichever server is entered on first launch. Server owners create device tokens themselves in Vidi's Settings.

| Way | Who can install | Limits |
| --- | --- | --- |
| **Build from source** (this guide) | Anyone with a Mac and Xcode | 7-day installs with a free Apple ID; one year with a paid one. |
| **TestFlight** | Anyone you invite by email or public link; they install the TestFlight app on their Apple TV | Paid membership. Up to 100 internal and 10,000 external testers. External builds need a light Beta App Review; each build expires after 90 days. |
| **Ad hoc** | Up to 100 registered Apple TVs per year | Paid membership. You collect each device's identifier and install with Xcode yourself. There is no web install on tvOS. |
| **Unlisted App Store app** | Anyone with the direct link; not searchable | Full App Review. |

For most people **TestFlight** is the practical choice. The app is ready for it: there is no built-in server, the first launch asks for one, servers create and revoke their own device tokens, and `Info.plist` declares `ITSAppUsesNonExemptEncryption = NO` (standard HTTPS only), so uploads skip the export-compliance question.

1. Set up automatic uploads once, as described in [apple/README.md → TestFlight](../README.md#testflight). After that, every release that changes the apps reaches TestFlight on its own. To upload by hand instead, set Xcode's destination to **Any tvOS Device**, then choose **Product → Archive → Distribute App → TestFlight & App Store**.
2. In App Store Connect → **TestFlight**, add internal testers, or create an external group and enable a **public link**.
3. Builds from `apple/testflight.sh` can go to both internal and external groups.
4. Also for external testing, fill in **Beta App Review Information**: a test Vidi address and a device token so the reviewer can connect, plus a contact. App Store Connect may also ask for a privacy policy URL.
5. Testers install **TestFlight** from the App Store on their Apple TV and accept the invite. Builds expire after 90 days; the automatic uploads refresh them before then.
