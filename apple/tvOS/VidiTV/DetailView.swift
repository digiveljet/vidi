import SwiftUI

struct DetailView: View {
    @EnvironmentObject private var model: LibraryModel
    @Environment(\.openURL) private var openURL
    @Environment(\.dismiss) private var dismiss
    @StateObject private var detail = DetailModel()
    let id: Int
    @State private var preview: SimilarTitle?
    @State private var showVPN = false
    @State private var note = ""
    @State private var confirmDelete = false
    @State private var seriesChange: Bool?
    /// Set from a preview sheet: open a person page or a library title once the sheet is gone.
    @State private var personRoute: PersonRoute?
    @State private var openTitle: Int?

    var body: some View {
        Group {
            if let item = model.item(id) {
                content(item)
            } else {
                ProgressView()
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Vidi.ground.ignoresSafeArea())
        .task(id: id) {
            if let item = await model.refresh(id) {
                note = item.notes ?? ""
                await detail.load(item, api: model.api)
            }
        }
        .onChange(of: model.item(id)?.notes) { _, notes in note = notes ?? "" }
        .sheet(item: $preview) {
            PreviewSheet(title: $0, onPerson: { route in after { personRoute = route } }, onOpenTitle: { itemID in after { openTitle = itemID } })
        }
        .navigationDestination(item: $personRoute) { PersonView(route: $0) }
        .navigationDestination(item: $openTitle) { DetailView(id: $0) }
        .confirmationDialog("Delete this title?", isPresented: $confirmDelete, titleVisibility: .visible) {
            Button("Delete", role: .destructive) {
                Task { if await model.delete(id) { dismiss() } }
            }
            Button("Cancel", role: .cancel) {}
        }
        .confirmationDialog(seriesQuestion, isPresented: Binding(get: { seriesChange != nil }, set: { if !$0 { seriesChange = nil } }),
                            titleVisibility: .visible) {
            Button(seriesChange == true ? "Mark all seen" : "Mark all unseen") {
                if let watched = seriesChange { setWatched(watched) }
            }
            Button("Cancel", role: .cancel) {}
        }
    }

    /// Waits for the preview sheet to close before navigating.
    private func after(_ action: @escaping () -> Void) {
        preview = nil
        Task { try? await Task.sleep(for: .milliseconds(450)); action() }
    }

    private func content(_ item: VidiItem) -> some View {
        ScrollViewReader { proxy in
        ScrollView {
            VStack(alignment: .leading, spacing: 80) {
                HStack(alignment: .top, spacing: 80) {
                    aside(item)
                    VStack(alignment: .leading, spacing: 56) {
                        heading(item)
                        actions(item)
                        about(item)
                        if let key = detail.trailerKey { trailer(item, key) }
                        if item.isSeries { episodes(item).id("episodes") }
                        if let providers = detail.providers { whereToWatch(providers).id("watch") }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
                if !detail.similar.isEmpty { moreLikeThis(item).id("similar") }
            }
            .padding(.horizontal, Vidi.gutter)
            .padding(.vertical, 50)
        }
        #if DEBUG
        // `-vidiScrollTo episodes|watch|similar` scrolls there once loaded (for checking layouts).
        .task(id: detail.similar.count) {
            guard let target = UserDefaults.standard.string(forKey: "vidiScrollTo"), !detail.similar.isEmpty else { return }
            try? await Task.sleep(for: .seconds(1))
            proxy.scrollTo(target, anchor: .top)
        }
        #endif
        }
    }

    // MARK: Poster and scores

    private func aside(_ item: VidiItem) -> some View {
        VStack(alignment: .leading, spacing: 36) {
            PosterArtwork(item: item)
                .frame(width: 400)
                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                .hairline(12)
                // The one lifted poster on a detail page (DESIGN.md "Lifted poster").
                .shadow(color: .black.opacity(0.2), radius: 6, y: 2)
                .shadow(color: .black.opacity(0.3), radius: 50, y: 26)
            if !item.scores.isEmpty {
                VStack(alignment: .leading, spacing: 0) {
                    ForEach(item.scores, id: \.label) { scoreRow($0.label, $0.value) }
                }
                .frame(width: 400)
            }
        }
    }

    private func scoreRow(_ label: String, _ value: String) -> some View {
        HStack {
            Text(label).font(VidiFont.label).foregroundStyle(Vidi.quiet)
            Spacer()
            Text(value).font(VidiFont.data(26)).foregroundStyle(Vidi.ink)
        }
        .padding(.vertical, 14)
        .overlay(alignment: .bottom) { Rectangle().fill(Vidi.line).frame(height: 1) }
        .accessibilityElement(children: .combine)
    }

    // MARK: Title

    private func heading(_ item: VidiItem) -> some View {
        VStack(alignment: .leading, spacing: 18) {
            Text(item.title).font(VidiFont.headline).tracking(-2.2).foregroundStyle(Vidi.ink).lineLimit(3)
            Text([item.year, item.isSeries ? "TV series" : nil, item.runtime, item.genre].compactMap { $0 }.joined(separator: " · "))
                .font(VidiFont.body).foregroundStyle(Vidi.muted)
        }
    }

    /// One row, never a panel: Watched, Watch next, Rate, Delete (DESIGN.md "Title actions").
    private func actions(_ item: VidiItem) -> some View {
        HStack(spacing: 20) {
            Button { toggleWatched(item) } label: { Label("Watched", systemImage: "checkmark") }
                .buttonStyle(VidiButtonStyle(kind: .pill, isOn: item.isWatched))
                .accessibilityAddTraits(item.isWatched ? .isSelected : [])

            Button {
                Task { await model.update(item.id, watchNext: !item.watchNext,
                                          message: item.watchNext ? "Removed from Watch next." : "Added to Watch next.") }
            } label: { Label("Watch next", systemImage: item.watchNext ? "bookmark.fill" : "bookmark") }
            .buttonStyle(VidiButtonStyle(kind: .pill, isOn: item.watchNext))
            .accessibilityAddTraits(item.watchNext ? .isSelected : [])

            Menu {
                Button("No rating") { rate(item, 0) }
                ForEach((1...10).reversed(), id: \.self) { n in
                    Button { rate(item, n) } label: {
                        Label("\(n) / 10", systemImage: Int(item.personalRating ?? 0) == n ? "star.fill" : "star")
                    }
                }
            } label: {
                if let rating = item.personalRating {
                    Label("\(Int(rating))/10", systemImage: "star.fill")
                } else {
                    Label("Rate", systemImage: "star")
                }
            }
            .buttonStyle(VidiButtonStyle(kind: .pill, isOn: item.personalRating != nil))

            Button { confirmDelete = true } label: { Label("Delete", systemImage: "trash") }
                .buttonStyle(VidiButtonStyle(kind: .danger))
        }
        .focusSection()
    }

    private var seriesQuestion: String {
        let total = detail.episodes.count, seen = detail.watchedCount
        if seriesChange == true {
            let unseen = total - seen
            return "Mark all \(unseen) unseen \(unseen == 1 ? "episode" : "episodes") as seen?"
        }
        return "Mark all \(seen) seen \(seen == 1 ? "episode" : "episodes") as unseen?"
    }

    /// On a series with tracked episodes, Watched means every episode: ask first.
    private func toggleWatched(_ item: VidiItem) {
        let watched = !item.isWatched
        if item.isSeries && !detail.episodes.isEmpty { seriesChange = watched } else { setWatched(watched) }
    }

    private func setWatched(_ watched: Bool) {
        seriesChange = nil
        Task {
            let ok = await model.update(id, status: watched ? .watched : .wantToWatch,
                                        message: watched ? "Marked as watched." : "Marked as not watched.")
            if ok, model.item(id)?.isSeries == true { await detail.reloadEpisodes(id, api: model.api) }
        }
    }

    private func rate(_ item: VidiItem, _ n: Int) {
        Task { await model.update(item.id, rating: n, message: n == 0 ? "Rating cleared." : "Rated \(n)/10.") }
    }

    // MARK: About

    private func about(_ item: VidiItem) -> some View {
        VStack(alignment: .leading, spacing: 30) {
            if let plot = item.plot {
                Text(plot).font(VidiFont.bodyLarge).foregroundStyle(Vidi.ink).lineSpacing(8)
                    .frame(maxWidth: 1100, alignment: .leading)
            }
            // Selecting the field opens the tvOS keyboard (or the iPhone's Keyboard Input notification).
            TextField(item.notes == nil ? "Add a note" : "Your note", text: $note)
                .font(VidiFont.body)
                .frame(maxWidth: 1100, alignment: .leading)
                .onSubmit {
                    let trimmed = note.trimmingCharacters(in: .whitespacesAndNewlines)
                    guard trimmed != (item.notes ?? "") else { return }
                    Task { await model.update(item.id, notes: trimmed, message: trimmed.isEmpty ? "Note removed." : "Note saved.") }
                }
                .accessibilityLabel("Your note")
            if !item.directorNames.isEmpty || !item.castNames.isEmpty {
                VStack(alignment: .leading, spacing: 18) {
                    credit(item.directorNames.count > 1 ? "Directors" : "Director", item.directorNames)
                    credit("Cast", item.castNames)
                }
            }
        }
    }

    /// Each name opens that person's page.
    @ViewBuilder
    private func credit(_ term: String, _ names: [String]) -> some View {
        if !names.isEmpty {
            HStack(alignment: .center, spacing: 24) {
                Text(term).font(VidiFont.label).foregroundStyle(Vidi.quiet).frame(width: 140, alignment: .leading)
                FlowLayout(spacing: 14, lineSpacing: 14) {
                    ForEach(names, id: \.self) { name in
                        NavigationLink(value: PersonRoute(name: name)) { Text(name) }
                            .buttonStyle(VidiButtonStyle(kind: .quiet))
                    }
                }
            }
            .focusSection()
        }
    }

    // MARK: Trailer

    private func trailer(_ item: VidiItem, _ key: String) -> some View {
        VStack(alignment: .leading, spacing: 22) {
            Text("Trailer").font(VidiFont.section).foregroundStyle(Vidi.ink)
            Button { playTrailer(key) } label: {
                Color.clear.aspectRatio(16 / 9, contentMode: .fit)
                    .overlay { RemoteImage(url: URL(string: "https://img.youtube.com/vi/\(key)/hqdefault.jpg")) }
                    .overlay {
                        Image(systemName: "play.fill").font(.system(size: 40, weight: .bold)).foregroundStyle(Vidi.ink)
                            .frame(width: 110, height: 110)
                            .background(Vidi.scrim, in: Circle())
                    }
                    .clipped()
            }
            .buttonStyle(.card)
            .frame(width: 720)
            .accessibilityLabel("Play the \(item.title) trailer")
        }
    }

    private func playTrailer(_ key: String) {
        guard let url = URL(string: "youtube://www.youtube.com/watch?v=\(key)") else { return }
        openURL(url) { accepted in
            if !accepted { model.show("Install the YouTube app on this Apple TV to watch trailers.") }
        }
    }

    // MARK: Episodes

    private func episodes(_ item: VidiItem) -> some View {
        VStack(alignment: .leading, spacing: 30) {
            HStack(alignment: .firstTextBaseline) {
                Text("Episodes").font(VidiFont.section).foregroundStyle(Vidi.ink)
                Spacer()
                if !detail.episodes.isEmpty {
                    Text("\(detail.watchedCount)/\(detail.episodes.count) seen").font(VidiFont.data(24)).foregroundStyle(Vidi.muted)
                }
            }
            if !detail.episodes.isEmpty {
                ProgressBar(fraction: Double(detail.watchedCount) / Double(detail.episodes.count), height: 6)
            }
            if detail.seasonsLoading && detail.seasons.isEmpty {
                ProgressView()
            }
            if !detail.seasons.isEmpty {
                // The web wraps season buttons instead of scrolling them sideways.
                FlowLayout(spacing: 16, lineSpacing: 16) {
                    ForEach(detail.seasons) { s in
                        Button { detail.activeSeason = s.seasonNumber } label: {
                            HStack(spacing: 12) {
                                Text("Season \(s.seasonNumber)")
                                if s.episodesStored > 0 {
                                    Text("\(s.episodesWatched)/\(s.episodesStored)").font(VidiFont.data(20)).opacity(0.75)
                                }
                            }
                        }
                        .buttonStyle(VidiButtonStyle(kind: .pill, isOn: detail.activeSeason == s.seasonNumber))
                    }
                }
                .padding(.vertical, 8)
                .focusSection()
            }
            if !detail.seasonEpisodes.isEmpty {
                HStack(spacing: 16) {
                    Button("Mark all seen") { markSeason(item, true) }.buttonStyle(VidiButtonStyle())
                    Button("Unmark all") { markSeason(item, false) }.buttonStyle(VidiButtonStyle(kind: .quiet))
                }
                .focusSection()
                VStack(spacing: 6) {
                    ForEach(detail.seasonEpisodes) { ep in
                        Button { toggle(item, ep) } label: { EpisodeRow(episode: ep) }
                            .buttonStyle(RowButtonStyle())
                    }
                }
            } else if !detail.seasonsLoading && !detail.seasons.isEmpty {
                Text("No episodes loaded for this season.").font(VidiFont.label).foregroundStyle(Vidi.quiet)
            }
        }
    }

    private func toggle(_ item: VidiItem, _ ep: Episode) {
        Task {
            _ = await detail.toggle(ep, itemID: item.id, api: model.api)
            await syncSeriesStatus(item)
        }
    }

    private func markSeason(_ item: VidiItem, _ watched: Bool) {
        Task {
            _ = await detail.markSeason(watched, itemID: item.id, api: model.api)
            await syncSeriesStatus(item)
        }
    }

    /// The server makes a series watched only when every episode is seen (and not watched again
    /// when one is unmarked); fetch the result instead of saving a status ourselves.
    private func syncSeriesStatus(_ item: VidiItem) async {
        let before = model.item(item.id)?.isWatched
        let after = await model.refresh(item.id)?.isWatched
        if before == false && after == true { model.show("All episodes seen. Marked as watched.") }
    }

    // MARK: Where to watch

    private func whereToWatch(_ p: Providers) -> some View {
        VStack(alignment: .leading, spacing: 28) {
            HStack(spacing: 14) {
                Text("Where to watch").font(VidiFont.section).foregroundStyle(Vidi.ink)
                if let flag = p.flag { Text(flag).font(.system(size: 34)) }
            }
            if !p.stream.isEmpty { providerGroup("Stream / borrow", p.stream, quiet: false) }
            if !p.rental.isEmpty { providerGroup("Rent", p.rental, quiet: true) }
            if p.stream.isEmpty && p.rental.isEmpty {
                Text("Not available on Finnish services").font(VidiFont.body).foregroundStyle(Vidi.muted)
            }
            if !p.elsewhere.isEmpty {
                Button { withAnimation { showVPN.toggle() } } label: {
                    Label("Available via VPN", systemImage: showVPN ? "chevron.up" : "globe")
                }
                .buttonStyle(VidiButtonStyle(kind: .quiet))
                if showVPN {
                    ForEach(p.elsewhere, id: \.self) { c in
                        providerGroup("\(c.flag ?? "") \(c.country)", (c.flatrate ?? []) + (c.rent ?? []), quiet: false,
                                      rentNames: Set((c.rent ?? []).map(\.name)))
                    }
                }
            }
            if let source = p.source {
                Text("Reported by \(source)" + (p.updatedLabel.map { " · feed updated \($0)" } ?? "") + ". Provider catalogs can lag.")
                    .font(VidiFont.label).foregroundStyle(Vidi.quiet)
            }
        }
    }

    private func providerGroup(_ label: String, _ list: [Provider], quiet: Bool, rentNames: Set<String> = []) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            Text(label).font(VidiFont.label).foregroundStyle(Vidi.quiet)
            ScrollView(.horizontal) {
                HStack(spacing: 14) {
                    ForEach(list, id: \.self) { provider in
                        let isRent = quiet || rentNames.contains(provider.name)
                        Button { open(provider) } label: {
                            ProviderChip(provider: provider, quiet: isRent, note: !quiet && isRent ? "rent" : nil, opens: !provider.watchURLs.isEmpty)
                        }
                        .buttonStyle(RowButtonStyle(radius: 14))
                        .accessibilityHint(provider.watchURLs.isEmpty ? "" : "Opens this title in \(provider.name)")
                    }
                }
                .padding(.vertical, 14).padding(.horizontal, 4)
            }
            .scrollClipDisabled()
            .focusSection()
        }
    }

    private func open(_ provider: Provider) {
        model.openingWatchLink(provider)
        openURL.tryEach(provider.watchURLs) {
            model.openingWatchLink(nil)
            model.show(provider.watchURLs.isEmpty
                ? "Open \(provider.name) on your Apple TV to watch."
                : "Couldn't open \(provider.name). Is the app installed on this Apple TV?")
        }
    }

    // MARK: More like this

    private func moreLikeThis(_ item: VidiItem) -> some View {
        VStack(alignment: .leading, spacing: 22) {
            HStack(spacing: 24) {
                Text("More like this").font(VidiFont.section).foregroundStyle(Vidi.ink)
                Button { Task { await detail.refreshSimilar(item.id, api: model.api) } } label: {
                    Label("Other suggestions", systemImage: "arrow.triangle.2.circlepath")
                }
                .buttonStyle(VidiButtonStyle(kind: .quiet))
            }
            .focusSection()
            ScrollView(.horizontal) {
                LazyHStack(alignment: .top, spacing: 40) {
                    ForEach(detail.similar) { s in
                        TitleCard(title: s) { preview = s }.frame(width: 250)
                    }
                }
                .padding(.vertical, 30).padding(.horizontal, 4)
            }
            .scrollClipDisabled()
            .focusSection()
        }
    }
}

/// A TMDB title card (More like this, person filmography): focusable poster, then title and year.
struct TitleCard: View {
    @EnvironmentObject private var model: LibraryModel
    let title: SimilarTitle
    var tags: [String] = []
    var subtitle: String?
    let action: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            Button(action: action) {
                Color.clear.aspectRatio(2 / 3, contentMode: .fit)
                    .overlay { RemoteImage(url: model.api.imageURL(title.poster), fallback: title.title) }
                    .overlay(alignment: .topLeading) {
                        if !tags.isEmpty {
                            HStack(spacing: 6) { ForEach(tags, id: \.self) { PosterTag(text: $0, inverted: $0 != "TV") } }.padding(12)
                        }
                    }
                    .clipped()
            }
            .buttonStyle(.card)
            .accessibilityLabel(title.title)
            Text(title.title).font(VidiFont.cardTitle).foregroundStyle(Vidi.ink).lineLimit(1)
            HStack(spacing: 8) {
                if let subtitle {
                    Text(subtitle).font(VidiFont.meta).foregroundStyle(Vidi.quiet).lineLimit(1)
                } else {
                    if let year = title.year { Text(year.prefix(4)).font(VidiFont.meta).foregroundStyle(Vidi.quiet) }
                    if let r = title.rating, r != "0.0" {
                        Image(systemName: "star.fill").font(.system(size: 15)).foregroundStyle(Vidi.quiet)
                        Text(r).font(VidiFont.data(20)).foregroundStyle(Vidi.quiet)
                    }
                }
            }
        }
    }
}

struct EpisodeRow: View {
    @EnvironmentObject private var model: LibraryModel
    let episode: Episode

    var body: some View {
        HStack(spacing: 28) {
            ZStack {
                Circle().fill(episode.watched ? Vidi.ink : .clear)
                Circle().strokeBorder(episode.watched ? Vidi.ink : Vidi.lineStrong, lineWidth: 2)
                if episode.watched { Image(systemName: "checkmark").font(.system(size: 20, weight: .bold)).foregroundStyle(Vidi.ground) }
            }
            .frame(width: 44, height: 44)
            .accessibilityHidden(true)

            RemoteImage(url: model.api.imageURL(episode.stillPath))
                .frame(width: 224, height: 126)
                .clipShape(RoundedRectangle(cornerRadius: 8, style: .continuous))
                .hairline(8)
                .opacity(episode.watched ? 0.6 : 1)

            VStack(alignment: .leading, spacing: 8) {
                HStack(alignment: .firstTextBaseline, spacing: 14) {
                    Text("\(episode.episode)").font(VidiFont.data(24)).foregroundStyle(Vidi.quiet)
                    Text(episode.displayTitle).font(VidiFont.cardTitle).foregroundStyle(episode.watched ? Vidi.muted : Vidi.ink).lineLimit(1)
                }
                Text([episode.airDate, episode.runtime.flatMap { $0 > 0 ? "\($0) min" : nil }].compactMap { $0 }.joined(separator: " · "))
                    .font(VidiFont.meta).foregroundStyle(Vidi.quiet)
                if let overview = episode.overview, !overview.isEmpty {
                    Text(overview).font(VidiFont.label).foregroundStyle(Vidi.muted).lineLimit(2)
                }
            }
            Spacer(minLength: 0)
        }
        .padding(18)
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(episode.watched ? "Seen" : "Not seen"): episode \(episode.episode), \(episode.displayTitle)")
    }
}

/// A TMDB title that may not be in the library yet (More like this, person pages).
/// Like the web's preview: credits that open person pages, Add to library and Mark seen.
struct PreviewSheet: View {
    @EnvironmentObject private var model: LibraryModel
    @Environment(\.openURL) private var openURL
    let title: SimilarTitle
    var onPerson: ((PersonRoute) -> Void)?
    var onOpenTitle: ((Int) -> Void)?
    @State private var preview: TMDBPreview?
    @State private var adding = false
    @State private var markingSeen = false

    private var libraryItem: VidiItem? {
        guard let imdb = preview?.imdbID, !imdb.isEmpty else { return nil }
        return model.items.first { $0.imdbID == imdb }
    }

    var body: some View {
        HStack(alignment: .top, spacing: 70) {
            Color.clear.aspectRatio(2 / 3, contentMode: .fit)
                .overlay { RemoteImage(url: model.api.imageURL(preview?.poster ?? title.poster), fallback: title.title) }
                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                .hairline(12)
                .frame(width: 420)

            VStack(alignment: .leading, spacing: 30) {
                Text(preview?.title ?? title.title).font(VidiFont.headline).tracking(-2).foregroundStyle(Vidi.ink).lineLimit(3)
                HStack(spacing: 14) {
                    if let y = (preview?.year ?? title.year)?.prefix(4) { Text(y).font(VidiFont.body).foregroundStyle(Vidi.muted) }
                    if let r = preview?.runtime, r > 0 { Text("· \(r) min").font(VidiFont.body).foregroundStyle(Vidi.muted) }
                    if let rating = preview?.rating ?? title.rating, rating != "0.0" {
                        Text("·").foregroundStyle(Vidi.muted)
                        Image(systemName: "star.fill").foregroundStyle(Vidi.muted)
                        Text(rating).font(VidiFont.data(24)).foregroundStyle(Vidi.muted)
                    }
                }
                if let genres = preview?.genres, !genres.isEmpty {
                    HStack(spacing: 10) { ForEach(genres, id: \.self) { PosterTag(text: $0) } }
                }
                if let overview = preview?.overview, !overview.isEmpty {
                    Text(overview).font(VidiFont.bodyLarge).foregroundStyle(Vidi.ink).lineSpacing(8)
                        .lineLimit(7).frame(maxWidth: 1000, alignment: .leading)
                } else if preview == nil {
                    ProgressView()
                }
                if let preview {
                    VStack(alignment: .leading, spacing: 14) {
                        people(preview.directorLabel ?? "Director", preview.directors ?? [])
                        people("Cast", preview.cast ?? [])
                    }
                }
                actions
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(80)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Vidi.panel.ignoresSafeArea())
        .task { preview = try? await model.api.preview(title) }
    }

    private var actions: some View {
        HStack(spacing: 20) {
            if let item = libraryItem {
                Button { onOpenTitle?(item.id) } label: { Label("In library", systemImage: "checkmark") }
                    .buttonStyle(VidiButtonStyle(kind: .pill, isOn: true))
                    .disabled(onOpenTitle == nil)
            } else if let imdbID = preview?.imdbID, !imdbID.isEmpty {
                Button {
                    adding = true
                    Task { _ = await model.add(imdbID: imdbID); adding = false }
                } label: { Label(adding ? "Adding…" : "Add to library", systemImage: "plus") }
                .buttonStyle(VidiButtonStyle(kind: .primary))
                .disabled(adding)
            }
            if libraryItem?.isWatched == true {
                Label("Seen", systemImage: "checkmark").font(VidiFont.control).foregroundStyle(Vidi.muted)
            } else if let imdbID = preview?.imdbID, !imdbID.isEmpty {
                Button {
                    markingSeen = true
                    Task { _ = await model.addSeen(imdbID: imdbID); markingSeen = false }
                } label: { Label(markingSeen ? "Saving…" : "Mark seen", systemImage: "checkmark") }
                .buttonStyle(VidiButtonStyle())
                .disabled(markingSeen)
            }
            if let key = preview?.trailerKey, !key.isEmpty, let url = URL(string: "youtube://www.youtube.com/watch?v=\(key)") {
                Button {
                    openURL(url) { ok in if !ok { model.show("Install the YouTube app on this Apple TV to watch trailers.") } }
                } label: { Label("Trailer", systemImage: "play.fill") }
                .buttonStyle(VidiButtonStyle())
            }
        }
        .focusSection()
    }

    @ViewBuilder
    private func people(_ term: String, _ list: [CreditPerson]) -> some View {
        if !list.isEmpty {
            HStack(alignment: .center, spacing: 24) {
                Text(term).font(VidiFont.label).foregroundStyle(Vidi.quiet).frame(width: 160, alignment: .leading)
                HStack(spacing: 10) {
                    ForEach(list, id: \.self) { person in
                        Button(person.name) { onPerson?(PersonRoute(person)) }
                            .buttonStyle(VidiButtonStyle(kind: .quiet))
                            .disabled(onPerson == nil)
                    }
                }
            }
            .focusSection()
        }
    }
}

// MARK: - Person

/// A director's or actor's page, like the web's /person: portrait, life line, counts and bio,
/// then their titles in your library and their filmography.
struct PersonView: View {
    @EnvironmentObject private var model: LibraryModel
    let route: PersonRoute
    @State private var person: VidiPerson?
    @State private var error: String?
    @State private var group = ""
    @State private var visible = 30
    @State private var preview: SimilarTitle?
    @State private var personRoute: PersonRoute?
    @State private var openTitle: Int?

    private let columns = Array(repeating: GridItem(.flexible(), spacing: 40, alignment: .top), count: 6)

    var body: some View {
        Group {
            if let person {
                ScrollView { content(person) }
            } else if let error {
                ContentUnavailableView("Couldn’t load this person", systemImage: "person.crop.rectangle", description: Text(error))
            } else {
                ProgressView()
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Vidi.ground.ignoresSafeArea())
        .task(id: route) { await load() }
        .sheet(item: $preview) {
            PreviewSheet(title: $0, onPerson: { r in after { personRoute = r } }, onOpenTitle: { id in after { openTitle = id } })
        }
        .navigationDestination(item: $personRoute) { PersonView(route: $0) }
        .navigationDestination(item: $openTitle) { DetailView(id: $0) }
    }

    private func after(_ action: @escaping () -> Void) {
        preview = nil
        Task { try? await Task.sleep(for: .milliseconds(450)); action() }
    }

    private func load() async {
        error = nil
        do {
            let p = try await model.api.person(route)
            person = p
            group = p.groups.first?.id ?? ""
        } catch VidiAPIError.http(404) {
            error = "Person not found."
        } catch {
            self.error = "Could not load this person. Try again."
        }
    }

    private func content(_ p: VidiPerson) -> some View {
        VStack(alignment: .leading, spacing: 70) {
            head(p)
            let library = p.libraryCredits
            if !library.isEmpty {
                VStack(alignment: .leading, spacing: 10) {
                    sectionTitle("In your library", count: library.count)
                    ScrollView(.horizontal) {
                        LazyHStack(alignment: .top, spacing: 40) {
                            ForEach(library) { credit in
                                let tags = [credit.status == VidiStatus.watched.rawValue ? "Watched" : nil,
                                            credit.personalRating.map { "★ \($0)" }].compactMap { $0 }
                                TitleCard(title: credit.asPreview, tags: tags) { open(credit) }.frame(width: 250)
                            }
                        }
                        .padding(.vertical, 30).padding(.horizontal, 4)
                    }
                    .scrollClipDisabled()
                    .focusSection()
                }
            }
            if !p.groups.isEmpty { filmography(p) }
        }
        .padding(.horizontal, Vidi.gutter)
        .padding(.vertical, 50)
    }

    private func head(_ p: VidiPerson) -> some View {
        HStack(alignment: .top, spacing: 70) {
            Color.clear.aspectRatio(2 / 3, contentMode: .fit)
                .overlay { RemoteImage(url: model.api.imageURL(p.profile), fallback: p.name) }
                .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                .hairline(12)
                .frame(width: 300)
            VStack(alignment: .leading, spacing: 18) {
                if let kicker = p.knownForLabel {
                    Text(kicker.uppercased()).font(VidiFont.label).tracking(2).foregroundStyle(Vidi.quiet)
                }
                Text(p.name).font(VidiFont.headline).tracking(-2.2).foregroundStyle(Vidi.ink).lineLimit(2)
                if let life = p.lifeLine { Text(life).font(VidiFont.body).foregroundStyle(Vidi.muted) }
                HStack(spacing: 30) {
                    stat(p.libraryCredits.count, "in your library")
                    let seen = p.libraryCredits.filter { $0.status == VidiStatus.watched.rawValue }.count
                    if seen > 0 { stat(seen, "watched") }
                }
                if let bio = p.biography, !bio.isEmpty {
                    // tvOS can't scroll inside a paragraph, so the bio stays clamped.
                    Text(bio).font(VidiFont.body).foregroundStyle(Vidi.ink).lineSpacing(6).lineLimit(6)
                        .frame(maxWidth: 1100, alignment: .leading)
                        .padding(.top, 8)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    private func stat(_ n: Int, _ label: String) -> some View {
        Text("\(n)").font(VidiFont.data(26)).foregroundStyle(Vidi.ink) + Text(" \(label)").font(VidiFont.body).foregroundStyle(Vidi.muted)
    }

    private func sectionTitle(_ title: String, count: Int) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 18) {
            Text(title).font(VidiFont.section).foregroundStyle(Vidi.ink)
            Text("\(count)").font(VidiFont.data(24)).foregroundStyle(Vidi.quiet)
        }
    }

    private func open(_ credit: PersonCredit) {
        if credit.inLibrary, let slug = credit.librarySlug, let item = model.item(slug: slug) { openTitle = item.id }
        else { preview = credit.asPreview }
    }

    private func filmography(_ p: VidiPerson) -> some View {
        let groups = p.groups
        let items = groups.first { $0.id == group }?.items ?? []
        return VStack(alignment: .leading, spacing: 30) {
            HStack(spacing: 30) {
                Text("Filmography").font(VidiFont.section).foregroundStyle(Vidi.ink)
                if groups.count > 1 {
                    HStack(spacing: 14) {
                        ForEach(groups, id: \.id) { g in
                            Button { group = g.id; visible = 30 } label: {
                                HStack(spacing: 10) {
                                    Text(g.label)
                                    Text("\(g.items.count)").font(VidiFont.data(20)).opacity(0.75)
                                }
                            }
                            .buttonStyle(VidiButtonStyle(kind: .pill, isOn: group == g.id))
                        }
                    }
                    .focusSection()
                }
            }
            LazyVGrid(columns: columns, alignment: .leading, spacing: 60) {
                ForEach(items.prefix(visible)) { credit in
                    let tags = [credit.inLibrary ? "In library" : nil, credit.isSeries ? "TV" : nil].compactMap { $0 }
                    TitleCard(title: credit.asPreview, tags: tags, subtitle: credit.meta(group: group)) { open(credit) }
                }
            }
            .focusSection()
            if visible < items.count {
                Button("Show more (\(items.count - visible))") { visible += 30 }
                    .buttonStyle(VidiButtonStyle())
            }
        }
    }
}
