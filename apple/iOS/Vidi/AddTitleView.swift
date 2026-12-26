import SwiftUI

/// Finds a film or series on OMDb and adds it to the library, like the web's Add title dialog:
/// a result opens a preview first, and only its button saves anything.
struct AddTitleView: View {
    @EnvironmentObject private var model: LibraryModel
    @Environment(\.dismiss) private var dismiss
    @State private var query = AddTitleView.launchQuery ?? ""
    @FocusState private var searchFocused: Bool
    @State private var results: [OMDbTitle] = []
    /// The query `results` belong to.
    @State private var searched = ""
    @State private var error: String?
    /// Raised to run the same search again after it failed.
    @State private var attempt = 0

    private var trimmed: String { query.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        NavigationStack {
            ScrollView {
                content
                    .padding(.top, 8)
                    .padding(.bottom, 40)
                    .gutter()
            }
            .scrollDismissesKeyboard(.immediately)
            .background(Vidi.panel.ignoresSafeArea())
            .navigationTitle("Add a title")
            .navigationBarTitleDisplayMode(.inline)
            // Not .searchable: its active state replaces the bar, and Done with it.
            .safeAreaInset(edge: .top, spacing: 0) {
                searchField.gutter().padding(.vertical, 8).background(Vidi.panel)
            }
            .onAppear { searchFocused = results.isEmpty }
            .task(id: "\(attempt) \(trimmed)") { await search() }
            .navigationDestination(for: OMDbTitle.self) { AddTitlePreview(result: $0) }
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Done") { dismiss() } }
            }
        }
        // The app's own toast is behind this sheet; it also makes the VoiceOver announcement.
        .overlay(alignment: .top) {
            if let message = model.toast { ToastBanner(message: message).accessibilityHidden(true) }
        }
    }

    private var searchField: some View {
        HStack(spacing: 10) {
            Image(systemName: "magnifyingglass").foregroundStyle(Vidi.quiet).accessibilityHidden(true)
            TextField("Search movies, TV shows…", text: $query)
                .autocorrectionDisabled()
                .submitLabel(.search)
                .onSubmit { attempt += 1 }
                .focused($searchFocused)
            if !query.isEmpty {
                Button { query = ""; searchFocused = true } label: {
                    Image(systemName: "xmark.circle.fill").foregroundStyle(Vidi.quiet)
                        .frame(width: 44, height: 44).contentShape(Rectangle())
                }
                .padding(.trailing, -12)
                .accessibilityLabel("Clear search")
            }
        }
        .vidiField()
    }

    @ViewBuilder
    private var content: some View {
        if let error {
            ContentUnavailableView {
                Label("Search failed", systemImage: "exclamationmark.triangle")
            } description: {
                Text(error)
            } actions: {
                Button("Try again") { attempt += 1 }.buttonStyle(VidiButtonStyle(kind: .primary))
            }
        } else if trimmed.count < 2 {
            ContentUnavailableView("Find a movie or TV show", systemImage: "magnifyingglass",
                                   description: Text("Search by name. Add a year to narrow it down."))
        } else if !results.isEmpty {
            LazyVStack(spacing: 0) {
                ForEach(results) { title in
                    NavigationLink(value: title) { row(title) }.buttonStyle(PressStyle())
                }
            }
        } else if searched != trimmed {
            ProgressView().tint(Vidi.muted).frame(maxWidth: .infinity).padding(.top, 80)
        } else {
            ContentUnavailableView.search(text: trimmed)
        }
    }

    private func row(_ title: OMDbTitle) -> some View {
        HStack(spacing: 14) {
            RemoteImage(url: model.api.imageURL(title.poster), fallback: title.title)
                .frame(width: 48, height: 72)
                .clipShape(RoundedRectangle(cornerRadius: 5, style: .continuous))
                .hairline(5)
            VStack(alignment: .leading, spacing: 4) {
                Text(title.title).font(VidiFont.cardTitle).foregroundStyle(Vidi.ink)
                    .lineLimit(2).multilineTextAlignment(.leading)
                Text([title.year, title.kindLabel].compactMap { $0 }.joined(separator: " · "))
                    .font(VidiFont.meta).foregroundStyle(Vidi.quiet)
            }
            Spacer(minLength: 0)
            if model.isInLibrary(imdbID: title.imdbID) {
                PosterTag(text: "In library", inverted: true)
            } else {
                Image(systemName: "chevron.right").font(VidiFont.meta).foregroundStyle(Vidi.quiet).accessibilityHidden(true)
            }
        }
        .padding(.vertical, 8)
        .accessibilityElement(children: .combine)
    }

    private func search() async {
        let query = trimmed
        // Coming back from a preview runs this again; keep the results instead of spending OMDb quota.
        guard query != searched || error != nil else { return }
        error = nil
        guard query.count >= 2 else {
            results = []
            searched = ""
            return
        }
        try? await Task.sleep(for: .milliseconds(350))
        guard !Task.isCancelled else { return }
        do {
            let found = try await model.api.searchTitles(query)
            try Task.checkCancellation()
            results = found
            searched = query
        } catch {
            // A newer keystroke replaced this search.
            guard !Task.isCancelled else { return }
            self.error = error.localizedDescription
        }
    }

    /// Debug builds accept `-vidiAddTitle <text>` to open this sheet with a search (for checking layouts).
    private static var launchQuery: String? {
        #if DEBUG
        return UserDefaults.standard.string(forKey: "vidiAddTitle")
        #else
        return nil
        #endif
    }

    static var opensAtLaunch: Bool { launchQuery != nil }
}

private struct AddTitlePreview: View {
    @EnvironmentObject private var model: LibraryModel
    let result: OMDbTitle
    @State private var details: OMDbTitle?
    @State private var error: String?
    @State private var adding = false

    private var title: OMDbTitle { details ?? result }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                HStack(alignment: .top, spacing: 16) {
                    Color.clear.aspectRatio(2 / 3, contentMode: .fit)
                        .overlay { RemoteImage(url: model.api.imageURL(title.poster), fallback: title.title) }
                        .clipShape(RoundedRectangle(cornerRadius: 8, style: .continuous))
                        .hairline(8)
                        .frame(width: 116)
                    VStack(alignment: .leading, spacing: 8) {
                        Text(title.title).font(VidiFont.headline).tracking(-0.6).foregroundStyle(Vidi.ink)
                            .lineLimit(4).minimumScaleFactor(0.7)
                        Text([title.year, title.kindLabel, title.runtime].compactMap { $0 }.joined(separator: " · "))
                            .font(VidiFont.label).foregroundStyle(Vidi.muted)
                        if let genre = title.genre { Text(genre).font(VidiFont.meta).foregroundStyle(Vidi.quiet) }
                        if let rating = title.imdbRating {
                            Text("IMDb \(rating)").font(VidiFont.data(13)).foregroundStyle(Vidi.muted)
                        }
                    }
                }

                actions

                if let plot = title.plot {
                    Text(plot).font(VidiFont.body).foregroundStyle(Vidi.ink).lineSpacing(4)
                }
                if let director = title.director { credit("Director", director) }
                if let actors = title.actors { credit("Cast", actors) }

                if let error {
                    VStack(alignment: .leading, spacing: 12) {
                        Text("Couldn’t load the details. \(error)").font(VidiFont.label).foregroundStyle(Vidi.muted)
                        Button("Try again") { Task { await load() } }.buttonStyle(VidiButtonStyle())
                    }
                } else if details == nil {
                    ProgressView().tint(Vidi.muted).frame(maxWidth: .infinity)
                }
            }
            .frame(maxWidth: 640, alignment: .leading)
            .frame(maxWidth: .infinity)
            .padding(.vertical, 20)
            .gutter()
        }
        .background(Vidi.panel.ignoresSafeArea())
        .navigationBarTitleDisplayMode(.inline)
        .task { if details == nil { await load() } }
    }

    private var actions: some View {
        FlowLayout(spacing: 8, lineSpacing: 8) {
            if model.isInLibrary(imdbID: title.imdbID) {
                Label("In library", systemImage: "checkmark").font(VidiFont.control).foregroundStyle(Vidi.muted).frame(minHeight: 44)
            } else {
                Button {
                    adding = true
                    Task { _ = await model.add(imdbID: title.imdbID); adding = false }
                } label: { Label(adding ? "Adding…" : "Add to library", systemImage: "plus") }
                .buttonStyle(VidiButtonStyle(kind: .primary))
                .disabled(adding)
            }
            if let url = URL(string: "https://www.imdb.com/title/\(title.imdbID)/") {
                Link(destination: url) { Label("IMDb", systemImage: "arrow.up.forward") }.buttonStyle(VidiButtonStyle())
            }
        }
    }

    private func credit(_ term: String, _ names: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 14) {
            Text(term).font(VidiFont.label).foregroundStyle(Vidi.quiet).frame(width: 80, alignment: .leading)
            Text(names).font(VidiFont.label).foregroundStyle(Vidi.ink)
        }
        .accessibilityElement(children: .combine)
    }

    private func load() async {
        error = nil
        do {
            details = try await model.api.titleDetails(imdbID: result.imdbID)
        } catch {
            guard !Task.isCancelled else { return }
            self.error = error.localizedDescription
        }
    }
}
