import CoreText
import SwiftUI
import UIKit

/// Vidi's night ladder (DESIGN.md). Pure monochrome: ink is the only "colour", posters bring the rest.
/// Each app adds its own layout constants (such as `gutter`) in an extension.
enum Vidi {
    static let ground = Color(hex: 0x0a0b0e)
    static let raised = Color(hex: 0x121318)
    static let panel = Color(hex: 0x16171c)
    static let control = Color(hex: 0x212329)
    static let controlHover = Color(hex: 0x2b2d34)
    static let line = Color.white.opacity(0.08)
    static let lineStrong = Color.white.opacity(0.16)
    static let ink = Color(hex: 0xeeeef1)
    static let inkBright = Color.white
    static let muted = Color(hex: 0xa4a6ae)
    static let quiet = Color(hex: 0x868891)
    /// Tags and controls drawn on artwork stay night-toned (The Night Tag Rule).
    static let scrim = Color(hex: 0x0a0b0e).opacity(0.74)
}

extension Color {
    init(hex: UInt32) {
        self.init(.sRGB, red: Double((hex >> 16) & 0xff) / 255, green: Double((hex >> 8) & 0xff) / 255,
                  blue: Double(hex & 0xff) / 255)
    }
}

// MARK: - Type

/// Archivo variable (bundled, OFL), with its weight and width axes. Falls back to the system font.
/// Each app defines its own type scale (`display`, `body`, …) in an extension.
enum VidiFont {
    /// The variable font straight from the bundled file. Its named instances report family names like
    /// "Archivo SemiBold", so looking it up by the name "Archivo" would silently fall back to Helvetica.
    private static let base: CTFontDescriptor? = {
        guard let url = Bundle.main.url(forResource: "archivo-variable", withExtension: "woff2"),
              let descriptors = CTFontManagerCreateFontDescriptorsFromURL(url as CFURL) as? [CTFontDescriptor] else { return nil }
        return descriptors.first
    }()

    /// Archivo as a Core Text font (toll-free bridged to UIFont), or nil when the bundled font is missing.
    static func ctFont(_ size: CGFloat, weight: CGFloat, width: CGFloat = 100) -> CTFont? {
        guard let base else { return nil }
        var descriptor = CTFontDescriptorCreateCopyWithVariation(base, 0x7767_6874 as CFNumber, weight)  // 'wght'
        descriptor = CTFontDescriptorCreateCopyWithVariation(descriptor, 0x7764_7468 as CFNumber, width)   // 'wdth'
        return CTFontCreateWithFontDescriptor(descriptor, size, nil)
    }

    static func archivo(_ size: CGFloat, weight: CGFloat, width: CGFloat = 100) -> Font {
        guard let font = ctFont(size, weight: weight, width: width) else {
            return .system(size: size, weight: Font.Weight(cssWeight: weight), design: .default)
        }
        return Font(font)
    }

    /// For UIKit chrome such as navigation bar titles.
    static func uiFont(_ size: CGFloat, weight: CGFloat, width: CGFloat = 100) -> UIFont {
        ctFont(size, weight: weight, width: width).map { $0 as UIFont }
            ?? .systemFont(ofSize: size, weight: weight >= 600 ? .semibold : .regular)
    }

    /// Machine facts only: counts, scores, ratings, episode numbers (The Machine Facts Rule).
    static func data(_ size: CGFloat) -> Font { .system(size: size, weight: .regular, design: .monospaced) }
}

private extension Font.Weight {
    init(cssWeight w: CGFloat) {
        switch w {
        case ..<450: self = .regular
        case ..<550: self = .medium
        case ..<650: self = .semibold
        default: self = .bold
        }
    }
}

// MARK: - Surfaces

extension View {
    /// The 1px inset hairline every panel and control carries.
    func hairline(_ radius: CGFloat, color: Color = Vidi.line) -> some View {
        overlay(RoundedRectangle(cornerRadius: radius, style: .continuous).strokeBorder(color, lineWidth: 1))
    }
}
