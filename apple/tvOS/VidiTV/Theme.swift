import SwiftUI

extension Vidi {
    /// Page gutter for the TV safe area.
    static let gutter: CGFloat = 80
}

// MARK: - Type

/// The TV type scale. Archivo loading lives in apple/AppleShared/Palette.swift.
extension VidiFont {
    // Hierarchy, scaled from the web rem sizes for viewing distance.
    static let display = archivo(76, weight: 660)                 // "Library"
    static let headline = archivo(68, weight: 660)                // Title on a detail page
    static let section = archivo(38, weight: 620, width: 112)     // Watch next, My Vidi, Episodes…
    static let cardTitle = archivo(27, weight: 600, width: 105)   // Poster titles
    static let compactTitle = archivo(22, weight: 600, width: 105) // Watch next (compact) titles
    static let bodyLarge = archivo(30, weight: 400)               // Plot
    static let body = archivo(26, weight: 400)
    static let meta = archivo(23, weight: 400)
    static let control = archivo(25, weight: 520)
    static let label = archivo(23, weight: 400)
    static let tag = archivo(17, weight: 560)
    static let wordmark = archivo(30, weight: 640, width: 112)
}

// MARK: - Surfaces

extension View {
    /// An 18px panel (Watch next, My Vidi, empty states).
    func vidiPanel(padding: CGFloat = 36) -> some View {
        self.padding(padding)
            .background(Vidi.panel, in: RoundedRectangle(cornerRadius: 24, style: .continuous))
            .hairline(24)
    }

    func sectionHeading(_ title: String, detail: String? = nil) -> some View {
        VStack(alignment: .leading, spacing: 22) {
            HStack(alignment: .firstTextBaseline, spacing: 18) {
                Text(title).font(VidiFont.section).foregroundStyle(Vidi.ink)
                if let detail { Text(detail).font(VidiFont.meta).foregroundStyle(Vidi.quiet) }
            }
            self
        }
    }
}

// MARK: - Controls

/// Vidi buttons for the focus engine: ink fill means "on" (The One Ink Rule); focus lifts and brightens.
struct VidiButtonStyle: ButtonStyle {
    enum Kind { case primary, secondary, pill, segment, quiet, danger }
    var kind: Kind = .secondary
    var isOn = false

    func makeBody(configuration: Configuration) -> some View {
        VidiButtonBody(configuration: configuration, kind: kind, isOn: isOn)
    }
}

private struct VidiButtonBody: View {
    let configuration: ButtonStyle.Configuration
    let kind: VidiButtonStyle.Kind
    let isOn: Bool
    @Environment(\.isFocused) private var focused

    var body: some View {
        let filled = isOn || kind == .primary || kind == .danger
        let radius: CGFloat = kind == .pill || kind == .danger ? 999 : 14
        configuration.label
            .font(VidiFont.control)
            .lineLimit(1)
            .padding(.horizontal, kind == .pill || kind == .danger ? 30 : 32)
            .padding(.vertical, kind == .pill || kind == .danger ? 14 : 18)
            .foregroundStyle(kind == .danger ? .white : (filled ? Vidi.ground : (focused ? Vidi.inkBright : Vidi.muted)))
            .background(background(filled: filled), in: RoundedRectangle(cornerRadius: radius, style: .continuous))
            .hairline(radius, color: filled ? .clear : (focused ? Vidi.ink.opacity(0.7) : (kind == .pill ? Vidi.lineStrong : Vidi.line)))
            .scaleEffect(configuration.isPressed ? 0.97 : (focused ? 1.08 : 1))
            .shadow(color: .black.opacity(focused ? 0.45 : 0), radius: 18, y: 10)
            .animation(.easeOut(duration: 0.18), value: focused)
    }

    private func background(filled: Bool) -> Color {
        // The Destructive Exception: Delete is the one red control.
        if kind == .danger { return focused ? Color(red: 0.8, green: 0.165, blue: 0.204) : Color(red: 0.706, green: 0.137, blue: 0.173) }
        if filled { return focused ? Vidi.inkBright : Vidi.ink }
        if kind == .quiet && !focused { return .clear }
        return focused ? Vidi.controlHover : Vidi.control
    }
}

/// A night-toned tag on artwork, e.g. "TV", "Watch next", "Watched".
struct PosterTag: View {
    let text: String
    var inverted = false
    var struck = false
    var systemImage: String?

    var body: some View {
        HStack(spacing: 5) {
            if let systemImage { Image(systemName: systemImage).font(.system(size: 13, weight: .bold)) }
            Text(text).strikethrough(struck)
        }
        .font(VidiFont.tag)
        .foregroundStyle(inverted ? Vidi.ground : Vidi.ink)
        .padding(.horizontal, 11)
        .padding(.vertical, 6)
        .background(inverted ? AnyShapeStyle(Vidi.ink) : AnyShapeStyle(Vidi.scrim), in: Capsule())
    }
}

/// IMDb / RT / MC scores in mono, as on the web cards.
struct ScoreRow: View {
    let item: VidiItem
    var size: CGFloat = 21

    var body: some View {
        HStack(spacing: 18) {
            if let v = item.imdbRating { score("IMDb", v) }
            if let v = item.rtScore { score("RT", v) }
            if let v = item.metascore { score("MC", v) }
        }
    }

    private func score(_ label: String, _ value: String) -> some View {
        HStack(spacing: 6) {
            Text(label).font(VidiFont.archivo(size - 3, weight: 600)).foregroundStyle(Vidi.quiet)
            Text(value).font(VidiFont.data(size)).foregroundStyle(Vidi.muted)
        }
    }
}
