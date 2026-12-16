import SwiftUI

// MARK: - Images

/// Loads artwork; Vidi-hosted images get the bearer token, others never do. Cached in memory.
struct RemoteImage: View {
    @EnvironmentObject private var model: LibraryModel
    let url: URL?
    var fallback: String?
    @State private var image: UIImage?

    private static let cache: NSCache<NSURL, UIImage> = {
        let cache = NSCache<NSURL, UIImage>()
        cache.countLimit = 600
        return cache
    }()

    var body: some View {
        ZStack {
            Vidi.raised
            if let image {
                Image(uiImage: image).resizable().scaledToFill()
            } else if let fallback, let first = fallback.first {
                Text(String(first)).font(VidiFont.archivo(64, weight: 600)).minimumScaleFactor(0.2)
                    .foregroundStyle(Vidi.quiet.opacity(0.5)).padding(8)
            }
        }
        .task(id: url) {
            guard let url else { image = nil; return }
            if let cached = Self.cache.object(forKey: url as NSURL) { image = cached; return }
            guard let data = try? await model.api.imageData(from: url),
                  let decoded = await UIImage(data: data)?.byPreparingForDisplay() else { return }
            Self.cache.setObject(decoded, forKey: url as NSURL)
            image = decoded
        }
    }
}

/// A 2:3 poster that fills its frame without overflowing it.
struct PosterArtwork: View {
    @EnvironmentObject private var model: LibraryModel
    let item: VidiItem
    var small = false

    var body: some View {
        Color.clear
            .aspectRatio(2 / 3, contentMode: .fit)
            .overlay {
                RemoteImage(url: model.api.imageURL(small ? (item.posterSmall ?? item.poster) : (item.poster ?? item.posterSmall)),
                            fallback: item.title)
            }
            .clipped()
    }
}

// MARK: - Actions

/// Long-press actions shared by poster and Watch next cards.
struct ItemActions: View {
    @EnvironmentObject private var model: LibraryModel
    let item: VidiItem

    var body: some View {
        let watched = item.status == VidiStatus.watched.rawValue
        Button {
            Task {
                await model.update(item.id, status: watched ? .wantToWatch : .watched,
                                   watchNext: watched ? nil : false,
                                   message: watched ? "Marked as not watched." : "Marked as watched.")
            }
        } label: { Label(watched ? "Mark as not watched" : "Mark as watched", systemImage: "checkmark") }

        Button {
            Task {
                await model.update(item.id, watchNext: !item.watchNext,
                                   message: item.watchNext ? "Removed from Watch next." : "Added to Watch next.")
            }
        } label: {
            Label(item.watchNext ? "Remove from Watch next" : "Add to Watch next",
                  systemImage: item.watchNext ? "bookmark.slash" : "bookmark")
        }
    }
}

// MARK: - Progress

/// The series progress bar (DESIGN.md Measures): a rounded bar in hairline colour, the watched share in ink.
struct ProgressBar: View {
    let fraction: Double
    var height: CGFloat = 4

    var body: some View {
        GeometryReader { geo in
            ZStack(alignment: .leading) {
                Capsule().fill(Vidi.lineStrong)
                Capsule().fill(Vidi.ink)
                    .frame(width: geo.size.width)
                    .scaleEffect(x: max(0, min(1, fraction)), y: 1, anchor: .leading)
            }
            .animation(.easeOut(duration: 0.6), value: fraction)
        }
        .frame(height: height)
    }
}

// MARK: - Layout

/// Lays its children out in rows, wrapping to the next row when one is full
/// (season pills, the title action row, credited names).
struct FlowLayout: Layout {
    var spacing: CGFloat = 8
    var lineSpacing: CGFloat = 8

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let rows = arrange(subviews, width: proposal.width ?? .infinity)
        let width = rows.map(\.width).max() ?? 0
        let height = rows.map(\.height).reduce(0, +) + lineSpacing * CGFloat(max(rows.count - 1, 0))
        return CGSize(width: proposal.width ?? width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        for row in arrange(subviews, width: bounds.width) {
            var x = bounds.minX
            for i in row.indices {
                let size = subviews[i].sizeThatFits(.unspecified)
                subviews[i].place(at: CGPoint(x: x, y: y + (row.height - size.height) / 2), proposal: ProposedViewSize(size))
                x += size.width + spacing
            }
            y += row.height + lineSpacing
        }
    }

    private struct Row { var indices: [Int] = []; var width: CGFloat = 0; var height: CGFloat = 0 }

    private func arrange(_ subviews: Subviews, width: CGFloat) -> [Row] {
        var rows: [Row] = [Row()]
        for i in subviews.indices {
            let size = subviews[i].sizeThatFits(.unspecified)
            let needed = rows[rows.count - 1].indices.isEmpty ? size.width : rows[rows.count - 1].width + spacing + size.width
            if needed > width, !rows[rows.count - 1].indices.isEmpty {
                rows.append(Row())
            }
            var row = rows[rows.count - 1]
            row.width = row.indices.isEmpty ? size.width : row.width + spacing + size.width
            row.height = max(row.height, size.height)
            row.indices.append(i)
            rows[rows.count - 1] = row
        }
        return rows
    }
}

// MARK: - Watch links

extension OpenURLAction {
    /// Opens the first URL the system accepts (app link, then web page). Calls
    /// `fallback` when none opens, e.g. the service's app isn't installed.
    @MainActor
    func tryEach(_ urls: [URL], opened: @escaping () -> Void = {}, fallback: @escaping () -> Void) {
        guard let first = urls.first else { fallback(); return }
        let rest = Array(urls.dropFirst())
        self(first) { accepted in
            if accepted { opened(); return }
            Task { @MainActor in tryEach(rest, opened: opened, fallback: fallback) }
        }
    }
}

// MARK: - Keeping the library fresh

/// Reloads the library when the app comes back to the foreground and then every
/// `interval` while it stays open, so changes made on another device (a title added
/// to Watch next on the web or phone) show up without a manual refresh.
struct LibraryAutoRefresh: ViewModifier {
    @EnvironmentObject private var model: LibraryModel
    @Environment(\.scenePhase) private var scenePhase
    let interval: Duration

    func body(content: Content) -> some View {
        content.task(id: scenePhase) {
            guard scenePhase == .active else { return }
            // The first load at launch is the app's own `.task`; afterwards refresh on return.
            if !model.items.isEmpty {
                model.returnedToForeground()
                await model.load(quietly: true)
            }
            while !Task.isCancelled {
                try? await Task.sleep(for: interval)
                if Task.isCancelled { break }
                await model.load(quietly: true)
            }
        }
    }
}

extension View {
    func keepsLibraryFresh(every interval: Duration) -> some View {
        modifier(LibraryAutoRefresh(interval: interval))
    }
}
