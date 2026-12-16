# AppleShared

Swift sources and resources compiled into both native Vidi apps:
[apple/tvOS/VidiTV.xcodeproj](../tvOS) (Apple TV) and [apple/iOS/Vidi.xcodeproj](../iOS) (iPhone and iPad).
Each project references these files directly (an `AppleShared` group with path `../AppleShared`); there is no framework.

- `Models.swift`: library types, the Vidi API client, `LibraryModel` (loading, optimistic updates, connecting) and `VidiDevice`.
- `Keychain.swift`: the device token, stored under the app's bundle ID.
- `DetailModel.swift`: providers, trailer, More like this, seasons and episodes for a title page.
- `Palette.swift`: the night ladder colours, Archivo loading (`VidiFont.archivo`, `ctFont`, `uiFont`, `data`) and `hairline`.
- `SharedViews.swift`: `RemoteImage`, `PosterArtwork`, `ItemActions` and `DimensionLine`.
- `Fonts/`: Archivo variable (OFL).

Platform-specific type scales, gutters, buttons and screens stay in each app (`extension VidiFont { static let display … }`, `extension Vidi { static let gutter … }`).
When adding a file here, add it to both projects.
