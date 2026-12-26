import SwiftUI

// MARK: - Brand

struct VidiWordmark: View {
    var body: some View {
        HStack(spacing: 9) {
            Image("VidiMark").resizable().renderingMode(.template).scaledToFit().frame(height: 26)
            Text("Vidi").font(VidiFont.wordmark)
        }
        .foregroundStyle(Vidi.ink)
        .accessibilityElement(children: .combine)
        .accessibilityLabel("Vidi")
    }
}

// MARK: - Poster card

struct PosterCard: View {
    let item: VidiItem

    var body: some View {
        NavigationLink(value: item.id) {
            VStack(alignment: .leading, spacing: 9) {
                PosterArtwork(item: item)
                    // A bottom scrim keeps the status tags legible on bright posters.
                    .overlay(alignment: .bottom) {
                        LinearGradient(colors: [.clear, Vidi.ground.opacity(0.55)], startPoint: .top, endPoint: .bottom)
                            .frame(height: 56)
                    }
                    .overlay(alignment: .topLeading) { topTags.padding(7) }
                    .overlay(alignment: .topTrailing) {
                        if item.watchNext { PosterTag(text: "", inverted: true, systemImage: "bookmark.fill").padding(7) }
                    }
                    .overlay(alignment: .bottomLeading) { statusTags.padding(7) }
                    .clipShape(RoundedRectangle(cornerRadius: 6, style: .continuous))
                    .hairline(6)

                VStack(alignment: .leading, spacing: 3) {
                    Text(item.title).font(VidiFont.cardTitle).foregroundStyle(Vidi.ink).lineLimit(1)
                    Text(meta).font(VidiFont.meta).foregroundStyle(Vidi.quiet).lineLimit(1)
                    ScoreRow(item: item).padding(.top, 2)
                }
            }
        }
        .buttonStyle(PressStyle())
        .contextMenu { ItemActions(item: item) }
        .accessibilityLabel([item.title, item.year, item.kindLabel, item.statusLabel, item.watchNext ? "Watch next" : nil]
            .compactMap { $0 }.joined(separator: ", "))
    }

    private var meta: String {
        [item.year, item.isSeries ? "TV series" : nil].compactMap { $0 }.joined(separator: " · ")
    }

    private var topTags: some View {
        HStack(spacing: 4) {
            if item.isUpcoming { PosterTag(text: "Coming", inverted: true) }
            PosterTag(text: item.isSeries ? "TV" : "Movie")
        }
    }

    private var statusTags: some View {
        HStack(spacing: 4) {
            // As on the web: a chip only when watched (inverted to ink), plus your rating.
            if item.isWatched { PosterTag(text: "Watched", inverted: true) }
            if let rating = item.personalRating {
                PosterTag(text: String(format: "%.0f", rating), inverted: true, systemImage: "star.fill")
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
        NavigationLink(value: item.id) {
            VStack(alignment: .leading, spacing: 7) {
                PosterArtwork(item: item, small: true)
                    .overlay(alignment: .bottom) {
                        LinearGradient(colors: [.clear, Vidi.ground.opacity(0.55)], startPoint: .top, endPoint: .bottom)
                            .frame(height: 40)
                    }
                    .overlay(alignment: .bottom) { tags.padding(5) }
                    .clipShape(RoundedRectangle(cornerRadius: 5, style: .continuous))
                    .hairline(5)
                VStack(alignment: .leading, spacing: 1) {
                    Text(item.title).font(VidiFont.compactTitle).foregroundStyle(Vidi.ink).lineLimit(1)
                    Text(meta).font(VidiFont.meta).foregroundStyle(Vidi.quiet).lineLimit(1)
                }
            }
        }
        .buttonStyle(PressStyle())
        .contextMenu { ItemActions(item: item) }
        .accessibilityLabel([item.title, item.year, item.kindLabel, item.isWatched ? "Watched" : nil]
            .compactMap { $0 }.joined(separator: ", "))
    }

    private var meta: String {
        [item.year, item.isSeries ? "TV series" : nil].compactMap { $0 }.joined(separator: " · ")
    }

    private var tags: some View {
        HStack(spacing: 4) {
            if item.isWatched { PosterTag(text: "Watched", inverted: true) }
            Spacer(minLength: 0)
            if let rating = item.personalRating {
                PosterTag(text: String(format: "%.0f", rating), inverted: true, systemImage: "star.fill")
            }
        }
    }
}

// MARK: - Providers

/// A streaming service: logo and name. Filled for stream/borrow, quiet for rent.
struct ProviderChip: View {
    let provider: Provider
    var quiet = false
    var note: String?
    /// Tapping the chip opens the title in the service's app.
    var opens = false

    var body: some View {
        HStack(spacing: 9) {
            RemoteImage(url: provider.logoURL)
                .frame(width: 30, height: 30)
                .clipShape(RoundedRectangle(cornerRadius: 7, style: .continuous))
            Text(provider.name).font(VidiFont.control).foregroundStyle(quiet ? Vidi.muted : Vidi.ink).lineLimit(1)
            if let note { Text(note).font(VidiFont.meta).foregroundStyle(Vidi.quiet) }
            if opens { Image(systemName: "arrow.up.forward").font(VidiFont.meta).foregroundStyle(Vidi.quiet).accessibilityHidden(true) }
        }
        .padding(.leading, 7)
        .padding(.trailing, 14)
        .padding(.vertical, 7)
        .background(quiet ? Color.clear : Vidi.control, in: RoundedRectangle(cornerRadius: 12, style: .continuous))
        .hairline(12, color: quiet ? Vidi.lineStrong : Vidi.line)
    }
}

// MARK: - Toast

/// A short confirmation, dropped from the top like a system banner so it never hides the tab bar.
struct ToastBanner: View {
    let message: String

    var body: some View {
        Text(message)
            .font(VidiFont.control)
            .foregroundStyle(Vidi.ink)
            .multilineTextAlignment(.center)
            .padding(.horizontal, 18)
            .padding(.vertical, 12)
            .background(Vidi.panel, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
            .hairline(16)
            // A window above the page: the one place shadows belong.
            .shadow(color: .black.opacity(0.3), radius: 6, y: 2)
            .shadow(color: .black.opacity(0.45), radius: 30, y: 14)
            .padding(.horizontal, 24)
            .padding(.top, 6)
            .transition(.move(edge: .top).combined(with: .opacity))
            .accessibilityAddTraits(.updatesFrequently)
            .allowsHitTesting(false)
    }
}
