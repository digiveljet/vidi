import SwiftUI

// MARK: - Brand

struct VidiWordmark: View {
    var body: some View {
        HStack(spacing: 14) {
            Image("VidiMark").resizable().renderingMode(.template).scaledToFit().frame(height: 40)
            Text("Vidi").font(VidiFont.wordmark)
        }
        .foregroundStyle(Vidi.ink)
        .accessibilityElement(children: .combine)
        .accessibilityLabel("Vidi")
    }
}

// MARK: - Poster card

struct PosterCard: View {
    @EnvironmentObject private var model: LibraryModel
    let item: VidiItem

    var body: some View {
        VStack(alignment: .leading, spacing: 22) {
            NavigationLink(value: item.id) {
                PosterArtwork(item: item)
                    .overlay(alignment: .topLeading) { topTags.padding(12) }
                    .overlay(alignment: .bottomLeading) { statusTags.padding(12) }
            }
            .buttonStyle(.card)
            .contextMenu { ItemActions(item: item) }
            .accessibilityLabel(item.title)

            VStack(alignment: .leading, spacing: 6) {
                Text(item.title).font(VidiFont.cardTitle).foregroundStyle(Vidi.ink).lineLimit(1)
                Text(meta).font(VidiFont.meta).foregroundStyle(Vidi.quiet).lineLimit(1)
                ScoreRow(item: item).padding(.top, 2)
            }
        }
    }

    private var meta: String {
        [item.year, item.isSeries ? "TV series" : nil].compactMap { $0 }.joined(separator: " · ")
    }

    private var topTags: some View {
        HStack(spacing: 6) {
            if item.isUpcoming { PosterTag(text: "Coming", inverted: true) }
            PosterTag(text: item.isSeries ? "TV" : "Movie")
            if item.watchNext { PosterTag(text: "Watch next", inverted: true) }
        }
    }

    private var statusTags: some View {
        HStack(spacing: 6) {
            // As on the web: a chip only when watched (inverted to ink), plus your rating.
            if item.isWatched { PosterTag(text: "Watched", inverted: true) }
            if let rating = item.personalRating {
                PosterTag(text: String(format: "%.0f", rating), inverted: true, systemImage: "star.fill")
                    .font(VidiFont.data(17))
            }
        }
    }
}

// MARK: - Compact poster card (Watch next)

/// The library card at a smaller size, as in the web's Watch next panel: poster with
/// Watched and rating tags, then title and year. No type tags or scores.
struct CompactPosterCard: View {
    let item: VidiItem

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            NavigationLink(value: item.id) {
                PosterArtwork(item: item, small: true)
                    .overlay(alignment: .bottom) { tags.padding(8) }
            }
            .buttonStyle(.card)
            .contextMenu { ItemActions(item: item) }
            .accessibilityLabel([item.title, item.year, item.kindLabel, item.isWatched ? "Watched" : nil]
                .compactMap { $0 }.joined(separator: ", "))

            VStack(alignment: .leading, spacing: 4) {
                Text(item.title).font(VidiFont.compactTitle).foregroundStyle(Vidi.ink).lineLimit(1)
                Text(meta).font(VidiFont.label).foregroundStyle(Vidi.quiet).lineLimit(1)
            }
        }
    }

    private var meta: String {
        [item.year, item.isSeries ? "TV series" : nil].compactMap { $0 }.joined(separator: " · ")
    }

    private var tags: some View {
        HStack(spacing: 6) {
            if item.isWatched { PosterTag(text: "Watched", inverted: true) }
            Spacer(minLength: 0)
            if let rating = item.personalRating {
                PosterTag(text: String(format: "%.0f", rating), inverted: true, systemImage: "star.fill")
            }
        }
    }
}

// MARK: - Rows

/// A full-width focusable row (episodes, provider chips): quiet until focused, then lifted on the control fill.
struct RowButtonStyle: ButtonStyle {
    var radius: CGFloat = 16
    func makeBody(configuration: Configuration) -> some View { RowBody(configuration: configuration, radius: radius) }

    private struct RowBody: View {
        let configuration: ButtonStyle.Configuration
        let radius: CGFloat
        @Environment(\.isFocused) private var focused
        var body: some View {
            configuration.label
                .background(focused ? Vidi.controlHover : Color.clear, in: RoundedRectangle(cornerRadius: radius, style: .continuous))
                .hairline(radius, color: focused ? Vidi.ink.opacity(0.6) : .clear)
                .scaleEffect(configuration.isPressed ? 0.98 : (focused ? 1.03 : 1))
                .shadow(color: .black.opacity(focused ? 0.4 : 0), radius: 16, y: 8)
                .animation(.easeOut(duration: 0.18), value: focused)
        }
    }
}

/// A streaming service: logo and name. Filled for stream/borrow, quiet for rent.
struct ProviderChip: View {
    let provider: Provider
    var quiet = false
    var note: String?
    /// Selecting the chip opens the title in the service's app.
    var opens = false

    var body: some View {
        HStack(spacing: 14) {
            RemoteImage(url: provider.logoURL)
                .frame(width: 48, height: 48)
                .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
            Text(provider.name).font(VidiFont.control).foregroundStyle(quiet ? Vidi.muted : Vidi.ink)
            if let note { Text(note).font(VidiFont.label).foregroundStyle(Vidi.quiet) }
            if opens { Image(systemName: "arrow.up.forward").font(VidiFont.label).foregroundStyle(Vidi.quiet).accessibilityHidden(true) }
        }
        .padding(.leading, 10)
        .padding(.trailing, 22)
        .padding(.vertical, 10)
        .background(quiet ? Color.clear : Vidi.control, in: RoundedRectangle(cornerRadius: 14, style: .continuous))
        .hairline(14, color: quiet ? Vidi.lineStrong : Vidi.line)
    }
}
