import SwiftUI
import UIKit

// The phone and tablet type scale and controls. Colours and Archivo loading live in apple/AppleShared/Palette.swift.

// MARK: - Layout

/// Page gutter: 20pt on phones (DESIGN.md gutter-mobile), wider on iPad.
private struct Gutter: ViewModifier {
    @Environment(\.horizontalSizeClass) private var sizeClass
    func body(content: Content) -> some View { content.padding(.horizontal, sizeClass == .regular ? 36 : 20) }
}

/// Horizontal rails run edge to edge but start and end on the gutter.
private struct RailMargins: ViewModifier {
    @Environment(\.horizontalSizeClass) private var sizeClass
    func body(content: Content) -> some View {
        content.contentMargins(.horizontal, sizeClass == .regular ? 36 : 20, for: .scrollContent)
    }
}

extension View {
    func gutter() -> some View { modifier(Gutter()) }
    func railMargins() -> some View { modifier(RailMargins()) }
}

// MARK: - Type

extension VidiFont {
    /// Archivo at a size that follows the person's text size setting (read at launch), capped so titles stay on screen.
    private static func scaled(_ size: CGFloat, weight: CGFloat, width: CGFloat = 100,
                               style: UIFont.TextStyle = .body, cap: CGFloat = 1.6) -> Font {
        archivo(min(UIFontMetrics(forTextStyle: style).scaledValue(for: size), size * cap), weight: weight, width: width)
    }

    // The web's rem sizes, 1rem = 16pt (DESIGN.md typography).
    static let display = scaled(34, weight: 660, style: .largeTitle, cap: 1.3)
    static let headline = scaled(27, weight: 660, style: .title1, cap: 1.3)       // Title on a detail page
    static let section = scaled(21, weight: 620, width: 112, style: .title2)       // Watch next, My Vidi, Episodes…
    static let cardTitle = scaled(15, weight: 600, width: 105, style: .headline)   // Poster titles
    static let compactTitle = scaled(13, weight: 600, width: 105, style: .subheadline) // Watch next (compact) titles
    static let bodyLarge = scaled(17, weight: 400)                                 // Plot
    static let body = scaled(16, weight: 400)
    static let meta = scaled(13, weight: 400, style: .footnote)
    static let control = scaled(15, weight: 520, style: .callout, cap: 1.3)
    static let label = scaled(14, weight: 400, style: .subheadline)
    static let small = scaled(12, weight: 520, style: .caption1, cap: 1.3)
    static let tag = archivo(11, weight: 560)
    static let wordmark = archivo(20, weight: 640, width: 112)
}

// MARK: - Surfaces

extension View {
    /// An 18px panel (Watch next, My Vidi, empty states), 20pt padding on mobile.
    func vidiPanel(padding: CGFloat = 20) -> some View {
        self.padding(padding)
            .background(Vidi.panel, in: RoundedRectangle(cornerRadius: 18, style: .continuous))
            .hairline(18)
    }

    /// A section title over its content. The heading sits on the gutter; the content decides its own margins.
    func sectionHeading(_ title: String, detail: String? = nil) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                Text(title).font(VidiFont.section).foregroundStyle(Vidi.ink)
                if let detail { Text(detail).font(VidiFont.meta).foregroundStyle(Vidi.quiet).lineLimit(1) }
            }
            .gutter()
            self
        }
    }

    /// A text field on the control fill with a hairline.
    func vidiField() -> some View {
        self.font(VidiFont.body)
            .foregroundStyle(Vidi.ink)
            .padding(.horizontal, 14)
            .frame(minHeight: 48)
            .background(Vidi.control, in: RoundedRectangle(cornerRadius: 10, style: .continuous))
            .hairline(10)
    }
}

// MARK: - Controls

/// Vidi buttons for touch: ink fill means "on" (The One Ink Rule); pressing dims and settles.
/// At least 44pt tall (DESIGN.md: touch controls get 44px of hit area).
struct VidiButtonStyle: ButtonStyle {
    enum Kind { case primary, secondary, pill, segment, quiet }
    var kind: Kind = .secondary
    var isOn = false
    /// Stretch to the available width.
    var fill = false

    func makeBody(configuration: Configuration) -> some View {
        VidiButtonBody(configuration: configuration, kind: kind, isOn: isOn, fill: fill)
    }
}

private struct VidiButtonBody: View {
    let configuration: ButtonStyle.Configuration
    let kind: VidiButtonStyle.Kind
    let isOn: Bool
    let fill: Bool
    @Environment(\.isEnabled) private var enabled

    var body: some View {
        let filled = isOn || kind == .primary
        let radius: CGFloat = kind == .pill ? 999 : (kind == .segment ? 8 : 9)
        configuration.label
            .font(VidiFont.control)
            .lineLimit(1)
            .padding(.horizontal, kind == .pill ? 14 : 16)
            .frame(maxWidth: fill ? .infinity : nil, minHeight: kind == .pill ? 34 : (kind == .segment ? 40 : 44))
            .foregroundStyle(filled ? Vidi.ground : (kind == .quiet ? Vidi.muted : Vidi.ink))
            .background(background(filled: filled), in: RoundedRectangle(cornerRadius: radius, style: .continuous))
            .hairline(radius, color: border(filled: filled))
            // Pills look 34pt tall but keep a 44pt hit area.
            .padding(.vertical, kind == .pill ? 5 : 0)
            .contentShape(Rectangle())
            .opacity(enabled ? (configuration.isPressed ? 0.7 : 1) : 0.45)
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .animation(.easeOut(duration: 0.15), value: configuration.isPressed)
    }

    private func background(filled: Bool) -> Color {
        if filled { return configuration.isPressed ? Vidi.inkBright : Vidi.ink }
        switch kind {
        case .quiet, .segment: return .clear
        default: return configuration.isPressed ? Vidi.controlHover : Vidi.control
        }
    }

    private func border(filled: Bool) -> Color {
        if filled { return .clear }
        switch kind {
        case .pill: return Vidi.lineStrong
        case .quiet, .segment: return .clear
        default: return Vidi.line
        }
    }
}

/// The title action row (DESIGN.md "Title actions"): 44pt pills with a strong hairline,
/// ink fill when on, and the one red control for Delete.
struct TitleActionStyle: ButtonStyle {
    var isOn = false
    var destructive = false

    func makeBody(configuration: Configuration) -> some View {
        let fill: Color = destructive
            ? Color(red: 0.706, green: 0.137, blue: 0.173).opacity(configuration.isPressed ? 0.85 : 1)
            : (isOn ? (configuration.isPressed ? Vidi.inkBright : Vidi.ink) : (configuration.isPressed ? Vidi.controlHover : .clear))
        return configuration.label
            .font(VidiFont.control)
            .lineLimit(1)
            .padding(.horizontal, 16)
            .frame(minHeight: 44)
            .foregroundStyle(destructive ? .white : (isOn ? Vidi.ground : Vidi.ink))
            .background(fill, in: Capsule())
            .overlay { Capsule().strokeBorder(destructive || isOn ? .clear : Vidi.lineStrong, lineWidth: 1) }
            .contentShape(Capsule())
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .animation(.easeOut(duration: 0.15), value: configuration.isPressed)
    }
}

/// The three actions under a title (Trailer, Watch next, Rate): icon over a short word, equal widths.
struct ActionButtonStyle: ButtonStyle {
    var isOn = false
    var primary = false

    func makeBody(configuration: Configuration) -> some View {
        let filled = isOn || primary
        return configuration.label
            .labelStyle(StackedLabelStyle())
            .frame(maxWidth: .infinity, minHeight: 60)
            .foregroundStyle(filled ? Vidi.ground : Vidi.ink)
            .background(filled ? (configuration.isPressed ? Vidi.inkBright : Vidi.ink) : (configuration.isPressed ? Vidi.controlHover : Vidi.control),
                        in: RoundedRectangle(cornerRadius: 12, style: .continuous))
            .hairline(12, color: filled ? .clear : Vidi.line)
            .contentShape(Rectangle())
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .animation(.easeOut(duration: 0.15), value: configuration.isPressed)
    }
}

struct StackedLabelStyle: LabelStyle {
    func makeBody(configuration: Configuration) -> some View {
        VStack(spacing: 5) {
            // A fixed icon slot keeps the words on one baseline across buttons.
            configuration.icon.font(.system(size: 17, weight: .semibold)).frame(height: 22)
            configuration.title.font(VidiFont.small).lineLimit(1).minimumScaleFactor(0.8)
        }
        .padding(.horizontal, 6)
    }
}

/// Cards and rows: no chrome of their own, they just dim and settle when pressed.
struct PressStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .contentShape(Rectangle())
            .opacity(configuration.isPressed ? 0.75 : 1)
            .scaleEffect(configuration.isPressed ? 0.98 : 1)
            .animation(.easeOut(duration: 0.15), value: configuration.isPressed)
    }
}

/// A night-toned tag on artwork, e.g. "TV", "Watch next", "Watched".
struct PosterTag: View {
    let text: String
    var inverted = false
    var struck = false
    var systemImage: String?

    var body: some View {
        HStack(spacing: 3) {
            if let systemImage { Image(systemName: systemImage).font(.system(size: 8.5, weight: .bold)) }
            if !text.isEmpty { Text(text).strikethrough(struck) }
        }
        .font(VidiFont.tag)
        .foregroundStyle(inverted ? Vidi.ground : Vidi.ink)
        .padding(.horizontal, 7)
        .padding(.vertical, 3.5)
        .background(inverted ? AnyShapeStyle(Vidi.ink) : AnyShapeStyle(Vidi.scrim), in: Capsule())
    }
}

/// IMDb / RT / MC scores in mono, as on the web cards. Drops the later scores when the row is too narrow.
struct ScoreRow: View {
    let item: VidiItem
    var size: CGFloat = 12

    var body: some View {
        let scores = [("IMDb", item.imdbRating), ("RT", item.rtScore), ("MC", item.metascore)].compactMap { l, v in v.map { (l, $0) } }
        ViewThatFits(in: .horizontal) {
            ForEach((1...max(scores.count, 1)).reversed(), id: \.self) { n in
                HStack(spacing: 10) {
                    ForEach(scores.prefix(n), id: \.0) { score($0.0, $0.1) }
                }
            }
        }
    }

    private func score(_ label: String, _ value: String) -> some View {
        HStack(spacing: 4) {
            Text(label).font(VidiFont.archivo(size - 1.5, weight: 600)).foregroundStyle(Vidi.quiet)
            Text(value).font(VidiFont.data(size)).foregroundStyle(Vidi.muted)
        }
        .fixedSize()
    }
}
