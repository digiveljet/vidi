import SwiftUI
import PhotosUI

struct DetailView: View {
    @EnvironmentObject private var model: LibraryModel
    @Environment(\.openURL) private var openURL
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.dismiss) private var dismiss
    @StateObject private var detail = DetailModel()
    let id: Int
    @State private var preview: SimilarTitle?
    @State private var showVPN = false
    @State private var note = ""
    @State private var noteOpen = false
    @FocusState private var noteFocused: Bool
    @State private var confirmDelete = false
    @State private var seriesChange: Bool?
    @State private var pickingPoster = false
    @State private var posterPick: PhotosPickerItem?
    /// Set from a preview sheet: open a person page or a library title once the sheet is gone.
    @State private var personRoute: PersonRoute?
    @State private var openTitle: Int?
    @State private var playingTrailer: String?

    var body: some View {
        Group {
            if let item = model.item(id) {
                content(item)
            } else {
                ProgressView().tint(Vidi.muted)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Vidi.ground.ignoresSafeArea())
        .navigationBarTitleDisplayMode(.inline)
        .task(id: id) {
            if let item = await model.refresh(id) {
                note = item.notes ?? ""
                await detail.load(item, api: model.api)
            }
        }
        .onChange(of: model.item(id)?.notes) { _, notes in if !noteFocused { note = notes ?? "" } }
        .sheet(item: $preview) { title in
            PreviewSheet(title: title, onPerson: { route in after(sheet: { personRoute = route }) },
                         onOpenTitle: { itemID in after(sheet: { openTitle = itemID }) })
                .presentationDragIndicator(.visible)
                .presentationBackground(Vidi.panel)
        }
        .navigationDestination(item: $personRoute) { PersonView(route: $0) }
        .navigationDestination(item: $openTitle) { DetailView(id: $0) }
        .photosPicker(isPresented: $pickingPoster, selection: $posterPick, matching: .images)
        .onChange(of: posterPick) { _, pick in
            guard let pick else { return }
            posterPick = nil
            Task {
                guard let data = try? await pick.loadTransferable(type: Data.self),
                      let jpeg = UIImage(data: data)?.jpegData(compressionQuality: 0.9) else {
                    model.show("Couldn’t read that image.")
                    return
                }
                await model.uploadPoster(id, jpeg: jpeg)
            }
        }
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Menu {
                    Button { pickingPoster = true } label: { Label("Change poster", systemImage: "photo") }
                    if let imdb = model.item(id)?.imdbID, let url = URL(string: "https://www.imdb.com/title/\(imdb)/") {
                        Link(destination: url) { Label("Open on IMDb", systemImage: "arrow.up.forward") }
                    }
                } label: { Image(systemName: "ellipsis.circle") }
                .accessibilityLabel("More")
            }
        }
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

    private var regular: Bool { sizeClass == .regular }

    /// Waits for the preview sheet to close before navigating.
    private func after(sheet action: @escaping () -> Void) {
        preview = nil
        Task { try? await Task.sleep(for: .milliseconds(350)); action() }
    }

    private func content(_ item: VidiItem) -> some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 32) {
                    VStack(alignment: .leading, spacing: 20) {
                        header(item)
                        actions(item)
                    }
                    .gutter()
                    about(item).gutter()
                    if let key = detail.trailerKey { trailer(item, key).gutter().id("trailer") }
                    if item.isSeries { episodes(item).id("episodes") }
                    if let providers = detail.providers { whereToWatch(providers).id("watch") }
                    if !detail.similar.isEmpty { moreLikeThis(item).id("similar") }
                }
                .frame(maxWidth: 860, alignment: .leading)
                .frame(maxWidth: .infinity)
                .padding(.top, 8)
                .padding(.bottom, 48)
            }
            #if DEBUG
            // `-vidiScrollTo episodes|watch|similar` scrolls there once loaded, `-vidiOpenPreview YES`
            // opens the first "More like this" title and `-vidiPlayTrailer YES` starts the trailer (for checking layouts).
            .task(id: detail.trailerKey) {
                guard let key = detail.trailerKey, UserDefaults.standard.bool(forKey: "vidiPlayTrailer"),
                      !UserDefaults.standard.bool(forKey: "vidiOpenPreview") else { return }
                try? await Task.sleep(for: .seconds(1))
                proxy.scrollTo("trailer", anchor: .top)
                playingTrailer = key
            }
            .task(id: detail.similar.count) {
                guard !detail.similar.isEmpty else { return }
                try? await Task.sleep(for: .seconds(1))
                if let target = UserDefaults.standard.string(forKey: "vidiScrollTo") { proxy.scrollTo(target, anchor: .top) }
                if UserDefaults.standard.bool(forKey: "vidiOpenPreview") { preview = detail.similar.first }
            }
            #endif
        }
    }

    // MARK: Poster, title and scores

    /// DESIGN.md: below 900px the poster shrinks to a column beside the title and scores.
    private func header(_ item: VidiItem) -> some View {
        HStack(alignment: .top, spacing: regular ? 28 : 16) {
            PosterArtwork(item: item)
                .frame(width: regular ? 220 : 136)
                .clipShape(RoundedRectangle(cornerRadius: 8, style: .continuous))
                .hairline(8)
                // The one lifted poster on a detail page (DESIGN.md "Lifted poster").
                .shadow(color: .black.opacity(0.2), radius: 3, y: 2)
                .shadow(color: .black.opacity(0.3), radius: 25, y: 13)
                .contextMenu {
                    Button { pickingPoster = true } label: { Label("Change poster", systemImage: "photo") }
                }
                .accessibilityAction(named: "Change poster") { pickingPoster = true }

            VStack(alignment: .leading, spacing: 10) {
                Text(item.title).font(VidiFont.headline).tracking(-0.8).foregroundStyle(Vidi.ink)
                    .lineLimit(5).minimumScaleFactor(0.7)
                    .fixedSize(horizontal: false, vertical: true)
                Text([item.year, item.isSeries ? "TV series" : nil, item.runtime, item.genre].compactMap { $0 }.joined(separator: " · "))
                    .font(VidiFont.label).foregroundStyle(Vidi.muted)
                    .fixedSize(horizontal: false, vertical: true)
                if !item.scores.isEmpty {
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach(item.scores, id: \.label) { score in
                            scoreRow(regular ? score.label : score.short, score.value)
                        }
                    }
                    .padding(.top, 4)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    private func scoreRow(_ label: String, _ value: String) -> some View {
        HStack {
            Text(label).font(VidiFont.label).foregroundStyle(Vidi.quiet)
            Spacer()
            Text(value).font(VidiFont.data(15)).foregroundStyle(Vidi.ink)
        }
        .padding(.vertical, 7)
        .overlay(alignment: .bottom) { Rectangle().fill(Vidi.line).frame(height: 1) }
        .accessibilityElement(children: .combine)
    }

    // MARK: Title actions

    /// One row, never a panel: Watched, Watch next, Rate, Delete (DESIGN.md "Title actions").
    private func actions(_ item: VidiItem) -> some View {
        FlowLayout(spacing: 8, lineSpacing: 8) {
            Button { toggleWatched(item) } label: { Label("Watched", systemImage: "checkmark") }
                .buttonStyle(TitleActionStyle(isOn: item.isWatched))
                .accessibilityAddTraits(item.isWatched ? .isSelected : [])

            Button {
                Task { await model.update(item.id, watchNext: !item.watchNext,
                                          message: item.watchNext ? "Removed from Watch next." : "Added to Watch next.") }
            } label: { Label("Watch next", systemImage: item.watchNext ? "bookmark.fill" : "bookmark") }
            .buttonStyle(TitleActionStyle(isOn: item.watchNext))
            .accessibilityAddTraits(item.watchNext ? .isSelected : [])

            Menu {
                Picker("My rating", selection: Binding(
                    get: { Int(item.personalRating ?? 0) },
                    set: { rate(item, $0) }
                )) {
                    ForEach((1...10).reversed(), id: \.self) { n in Text("\(n) / 10").tag(n) }
                    Text("No rating").tag(0)
                }
            } label: {
                if let rating = item.personalRating {
                    Label { Text("\(Int(rating))").font(VidiFont.data(15)) + Text("/10").font(VidiFont.data(12)) } icon: { Image(systemName: "star.fill") }
                } else {
                    Label("Rate", systemImage: "star")
                }
            }
            .buttonStyle(TitleActionStyle(isOn: item.personalRating != nil))
            .accessibilityLabel(item.personalRating.map { "My rating \(Int($0)) of 10" } ?? "Rate")

            Button { confirmDelete = true } label: { Label("Delete", systemImage: "trash") }
                .buttonStyle(TitleActionStyle(destructive: true))
        }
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
        guard n != Int(item.personalRating ?? 0) else { return }
        Task { await model.update(item.id, rating: n, message: n == 0 ? "Rating cleared." : "Rated \(n)/10.") }
    }

    // MARK: About

    private func about(_ item: VidiItem) -> some View {
        VStack(alignment: .leading, spacing: 18) {
            if let plot = item.plot {
                Text(plot).font(VidiFont.bodyLarge).foregroundStyle(Vidi.ink).lineSpacing(5)
                    .frame(maxWidth: 680, alignment: .leading)
                    .fixedSize(horizontal: false, vertical: true)
            }
            noteField(item)
            if !item.directorNames.isEmpty || !item.castNames.isEmpty {
                VStack(alignment: .leading, spacing: 10) {
                    credit(item.directorNames.count > 1 ? "Directors" : "Director", item.directorNames)
                    credit("Cast", item.castNames)
                }
            }
        }
    }

    /// "Add a note" until there is one; then the note itself, editable in place and saved when you leave it.
    @ViewBuilder
    private func noteField(_ item: VidiItem) -> some View {
        if noteOpen || !note.isEmpty || item.notes != nil {
            TextField("Who recommended it, or what you thought", text: $note, axis: .vertical)
                .font(VidiFont.body)
                .foregroundStyle(Vidi.ink)
                .focused($noteFocused)
                .padding(.leading, 12)
                .padding(.vertical, 2)
                .overlay(alignment: .leading) {
                    Rectangle().fill(noteFocused ? Vidi.ink : Vidi.lineStrong).frame(width: 1)
                }
                .accessibilityLabel("Your note")
                .onChange(of: noteFocused) { _, focused in
                    guard !focused else { return }
                    noteOpen = false
                    let trimmed = note.trimmingCharacters(in: .whitespacesAndNewlines)
                    if trimmed != (item.notes ?? "") {
                        Task { await model.update(item.id, notes: trimmed, message: trimmed.isEmpty ? "Note removed." : "Note saved.") }
                    }
                }
                .toolbar {
                    if noteFocused {
                        ToolbarItemGroup(placement: .keyboard) {
                            Spacer()
                            Button("Done") { noteFocused = false }
                        }
                    }
                }
        } else {
            Button {
                noteOpen = true
                noteFocused = true
            } label: {
                Text("Add a note").font(VidiFont.label).foregroundStyle(Vidi.muted).underline(color: Vidi.lineStrong)
            }
            .buttonStyle(.plain)
            .frame(minHeight: 44)
        }
    }

    @ViewBuilder
    private func credit(_ term: String, _ names: [String]) -> some View {
        if !names.isEmpty {
            HStack(alignment: .firstTextBaseline, spacing: 14) {
                Text(term).font(VidiFont.label).foregroundStyle(Vidi.quiet).frame(width: 72, alignment: .leading)
                FlowLayout(spacing: 4, lineSpacing: 2) {
                    ForEach(Array(names.enumerated()), id: \.offset) { i, name in
                        NavigationLink(value: PersonRoute(name: name)) {
                            Text(name + (i < names.count - 1 ? "," : ""))
                                .font(VidiFont.label).foregroundStyle(Vidi.ink)
                                .underline(color: Vidi.lineStrong)
                                .padding(.vertical, 4)
                        }
                        .buttonStyle(PressStyle())
                        .accessibilityHint("Opens \(name)’s page")
                    }
                }
            }
        }
    }

    // MARK: Trailer

    private func trailer(_ item: VidiItem, _ key: String) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("Trailer").font(VidiFont.section).foregroundStyle(Vidi.ink)
            trailerCard(item, key)
        }
    }

    @ViewBuilder
    private func trailerCard(_ item: VidiItem, _ key: String) -> some View {
        if playingTrailer == key {
            TrailerFrame(key: key).frame(maxWidth: 680)
        } else {
            Button { playingTrailer = key } label: {
                Color.clear.aspectRatio(16 / 9, contentMode: .fit)
                    .overlay { RemoteImage(url: URL(string: "https://img.youtube.com/vi/\(key)/hqdefault.jpg")) }
                    .overlay {
                        Image(systemName: "play.fill").font(.system(size: 22, weight: .bold)).foregroundStyle(Vidi.ink)
                            .frame(width: 60, height: 60)
                            .background(Vidi.scrim, in: Circle())
                            .overlay { Circle().strokeBorder(.white.opacity(0.4), lineWidth: 1) }
                    }
                    .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                    .hairline(12)
            }
            .buttonStyle(PressStyle())
            .accessibilityLabel("Play the \(item.title) trailer")
            .frame(maxWidth: 680)
        }
    }

    // MARK: Episodes

    private func episodes(_ item: VidiItem) -> some View {
        VStack(alignment: .leading, spacing: 16) {
            VStack(alignment: .leading, spacing: 10) {
                HStack(alignment: .firstTextBaseline) {
                    Text("Episodes").font(VidiFont.section).foregroundStyle(Vidi.ink)
                    Spacer()
                    if !detail.episodes.isEmpty {
                        Text("\(detail.watchedCount)/\(detail.episodes.count) seen").font(VidiFont.data(13)).foregroundStyle(Vidi.muted)
                    }
                }
                if !detail.episodes.isEmpty {
                    ProgressBar(fraction: Double(detail.watchedCount) / Double(detail.episodes.count))
                        .accessibilityLabel("\(detail.watchedCount) of \(detail.episodes.count) episodes seen")
                }
                if detail.seasonsLoading && detail.seasons.isEmpty {
                    ProgressView().tint(Vidi.muted)
                }
                if !detail.seasons.isEmpty {
                    // The web wraps season buttons instead of scrolling them sideways.
                    FlowLayout(spacing: 8, lineSpacing: 0) {
                        ForEach(detail.seasons) { s in
                            Button { withAnimation(.easeOut(duration: 0.2)) { detail.activeSeason = s.seasonNumber } } label: {
                                HStack(spacing: 7) {
                                    Text("Season \(s.seasonNumber)")
                                    if s.episodesStored > 0 {
                                        Text("\(s.episodesWatched)/\(s.episodesStored)").font(VidiFont.data(12)).opacity(0.75)
                                    }
                                }
                            }
                            .buttonStyle(VidiButtonStyle(kind: .pill, isOn: detail.activeSeason == s.seasonNumber))
                            .accessibilityAddTraits(detail.activeSeason == s.seasonNumber ? .isSelected : [])
                        }
                    }
                    .padding(.top, 4)
                }
                if !detail.seasonEpisodes.isEmpty {
                    HStack(spacing: 10) {
                        Button("Mark all seen") { markSeason(item, true) }.buttonStyle(VidiButtonStyle())
                        Button("Unmark all") { markSeason(item, false) }.buttonStyle(VidiButtonStyle(kind: .quiet))
                    }
                }
            }
            .gutter()

            if !detail.seasonEpisodes.isEmpty {
                LazyVStack(spacing: 0) {
                    ForEach(detail.seasonEpisodes) { ep in
                        Button { toggle(item, ep) } label: { EpisodeRow(episode: ep) }
                            .buttonStyle(PressStyle())
                            .overlay(alignment: .bottom) { Rectangle().fill(Vidi.line).frame(height: 1) }
                    }
                }
                .gutter()
            } else if !detail.seasonsLoading && !detail.seasons.isEmpty {
                Text("No episodes loaded for this season.").font(VidiFont.label).foregroundStyle(Vidi.quiet).gutter()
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
        VStack(alignment: .leading, spacing: 16) {
            HStack(spacing: 8) {
                Text("Where to watch").font(VidiFont.section).foregroundStyle(Vidi.ink)
                if let flag = p.flag { Text(flag).font(.system(size: 20)) }
            }
            .gutter()
            if !p.stream.isEmpty { providerGroup("Stream / borrow", p.stream, quiet: false) }
            if !p.rental.isEmpty { providerGroup("Rent", p.rental, quiet: true) }
            if p.stream.isEmpty && p.rental.isEmpty {
                Text("Not available on Finnish services").font(VidiFont.body).foregroundStyle(Vidi.muted).gutter()
            }
            if !p.elsewhere.isEmpty {
                Button { withAnimation(.easeOut(duration: 0.2)) { showVPN.toggle() } } label: {
                    Label("Available via VPN", systemImage: showVPN ? "chevron.up" : "globe")
                }
                .buttonStyle(VidiButtonStyle(kind: .quiet))
                .padding(.leading, -16)
                .gutter()
                if showVPN {
                    ForEach(p.elsewhere, id: \.self) { c in
                        providerGroup("\(c.flag ?? "") \(c.country)", (c.flatrate ?? []) + (c.rent ?? []), quiet: false,
                                      rentNames: Set((c.rent ?? []).map(\.name)))
                    }
                }
            }
            if let source = p.source {
                Text(sourceLine(source, p.updatedLabel)).font(VidiFont.meta).foregroundStyle(Vidi.quiet).gutter()
            }
        }
    }

    private func sourceLine(_ source: String, _ updated: String?) -> String {
        "Reported by \(source)" + (updated.map { " · feed updated \($0)" } ?? "") + ". Provider catalogs can lag."
    }

    private func providerGroup(_ label: String, _ list: [Provider], quiet: Bool, rentNames: Set<String> = []) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(label).font(VidiFont.label).foregroundStyle(Vidi.quiet).gutter()
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
                    ForEach(list, id: \.self) { provider in
                        let isRent = quiet || rentNames.contains(provider.name)
                        let chip = ProviderChip(provider: provider, quiet: isRent, note: !quiet && isRent ? "rent" : nil, opens: !provider.watchURLs.isEmpty)
                        if provider.watchURLs.isEmpty {
                            chip
                        } else {
                            Button {
                                openURL.tryEach(provider.watchURLs) { model.show("Couldn't open \(provider.name).") }
                            } label: { chip }
                            .buttonStyle(.plain)
                            .accessibilityHint("Opens this title in \(provider.name)")
                        }
                    }
                }
            }
            .railMargins()
        }
    }

    // MARK: More like this

    private func moreLikeThis(_ item: VidiItem) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .firstTextBaseline) {
                Text("More like this").font(VidiFont.section).foregroundStyle(Vidi.ink)
                Spacer()
                Button {
                    Task { await detail.refreshSimilar(item.id, api: model.api) }
                } label: { Image(systemName: "arrow.triangle.2.circlepath").font(.system(size: 15, weight: .medium)) }
                .buttonStyle(VidiButtonStyle(kind: .quiet))
                .accessibilityLabel("Show other suggestions")
                .padding(.trailing, -16)
            }
            .gutter()
            ScrollView(.horizontal, showsIndicators: false) {
                LazyHStack(alignment: .top, spacing: 12) {
                    ForEach(detail.similar) { s in
                        Button { preview = s } label: { PreviewCard(title: s, width: regular ? 150 : 118) }
                            .buttonStyle(PressStyle())
                    }
                }
                .scrollTargetLayout()
            }
            .scrollTargetBehavior(.viewAligned)
            .railMargins()
        }
    }
}

/// A TMDB title card (More like this, person filmography): poster, title, year and rating.
struct PreviewCard: View {
    @EnvironmentObject private var model: LibraryModel
    let title: SimilarTitle
    /// Fixed for rails; nil fills a grid column.
    var width: CGFloat? = 118
    var tags: [String] = []

    var body: some View {
        VStack(alignment: .leading, spacing: 7) {
            Color.clear.aspectRatio(2 / 3, contentMode: .fit)
                .overlay { RemoteImage(url: model.api.imageURL(title.poster), fallback: title.title) }
                .overlay(alignment: .topLeading) {
                    if !tags.isEmpty {
                        HStack(spacing: 4) { ForEach(tags, id: \.self) { PosterTag(text: $0, inverted: $0 != "TV") } }.padding(6)
                    }
                }
                .clipShape(RoundedRectangle(cornerRadius: 6, style: .continuous))
                .hairline(6)
            Text(title.title).font(VidiFont.cardTitle).foregroundStyle(Vidi.ink).lineLimit(1)
            HStack(spacing: 5) {
                if let year = title.year { Text(year.prefix(4)).font(VidiFont.meta).foregroundStyle(Vidi.quiet) }
                if let r = title.rating, r != "0.0" {
                    Image(systemName: "star.fill").font(.system(size: 9)).foregroundStyle(Vidi.quiet)
                    Text(r).font(VidiFont.data(12)).foregroundStyle(Vidi.quiet)
                }
            }
        }
        .frame(width: width)
    }
}

// MARK: - Episode row

struct EpisodeRow: View {
    @EnvironmentObject private var model: LibraryModel
    let episode: Episode

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            ZStack {
                Circle().fill(episode.watched ? Vidi.ink : .clear)
                Circle().strokeBorder(episode.watched ? Vidi.ink : Vidi.lineStrong, lineWidth: 1.5)
                if episode.watched { Image(systemName: "checkmark").font(.system(size: 11, weight: .bold)).foregroundStyle(Vidi.ground) }
            }
            .frame(width: 24, height: 24)
            .padding(.top, 2)
            .accessibilityHidden(true)

            RemoteImage(url: model.api.imageURL(episode.stillPath))
                .frame(width: 104, height: 58)
                .clipShape(RoundedRectangle(cornerRadius: 6, style: .continuous))
                .hairline(6)
                .opacity(episode.watched ? 0.6 : 1)

            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 7) {
                    Text("\(episode.episode)").font(VidiFont.data(13)).foregroundStyle(Vidi.quiet)
                    Text(episode.displayTitle).font(VidiFont.cardTitle).foregroundStyle(episode.watched ? Vidi.muted : Vidi.ink)
                        .lineLimit(2).multilineTextAlignment(.leading)
                }
                let meta = [episode.airDate, episode.runtime.flatMap { $0 > 0 ? "\($0) min" : nil }].compactMap { $0 }
                if !meta.isEmpty {
                    Text(meta.joined(separator: " · ")).font(VidiFont.meta).foregroundStyle(Vidi.quiet)
                }
                if let overview = episode.overview, !overview.isEmpty {
                    Text(overview).font(VidiFont.meta).foregroundStyle(Vidi.muted).lineLimit(2).multilineTextAlignment(.leading)
                }
            }
            Spacer(minLength: 0)
        }
        .padding(.vertical, 12)
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(episode.watched ? "Seen" : "Not seen"): episode \(episode.episode), \(episode.displayTitle)")
        .accessibilityHint(episode.watched ? "Marks it not seen" : "Marks it seen")
    }
}

// MARK: - Preview

/// A TMDB title that may not be in the library yet (More like this, person pages). Shown as a bottom sheet.
/// Like the web's preview: credits that open person pages, Add to library, Mark seen and IMDb.
struct PreviewSheet: View {
    @EnvironmentObject private var model: LibraryModel
    @Environment(\.openURL) private var openURL
    let title: SimilarTitle
    var onPerson: ((PersonRoute) -> Void)?
    var onOpenTitle: ((Int) -> Void)?
    @State private var preview: TMDBPreview?
    @State private var adding = false
    @State private var markingSeen = false
    @State private var playingTrailer = false
    @State private var detent: PresentationDetent = .medium

    private var libraryItem: VidiItem? {
        guard let imdb = preview?.imdbID, !imdb.isEmpty else { return nil }
        return model.items.first { $0.imdbID == imdb }
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                HStack(alignment: .top, spacing: 16) {
                    Color.clear.aspectRatio(2 / 3, contentMode: .fit)
                        .overlay { RemoteImage(url: model.api.imageURL(preview?.poster ?? title.poster), fallback: title.title) }
                        .clipShape(RoundedRectangle(cornerRadius: 8, style: .continuous))
                        .hairline(8)
                        .frame(width: 116)

                    VStack(alignment: .leading, spacing: 8) {
                        Text(preview?.title ?? title.title).font(VidiFont.headline).tracking(-0.6).foregroundStyle(Vidi.ink)
                            .lineLimit(4).minimumScaleFactor(0.7)
                        HStack(spacing: 5) {
                            if let y = (preview?.year ?? title.year)?.prefix(4) { Text(y) }
                            if let r = preview?.runtime, r > 0 { Text("· \(r) min") }
                            if let rating = preview?.rating ?? title.rating, rating != "0.0" {
                                Text("·")
                                Image(systemName: "star.fill").font(.system(size: 10))
                                Text(rating).font(VidiFont.data(13))
                            }
                        }
                        .font(VidiFont.label).foregroundStyle(Vidi.muted)
                        if let genres = preview?.genres, !genres.isEmpty {
                            Text(genres.joined(separator: " · ")).font(VidiFont.meta).foregroundStyle(Vidi.quiet)
                        }
                    }
                }

                actions

                if playingTrailer, let key = preview?.trailerKey, !key.isEmpty { TrailerFrame(key: key) }

                if let overview = preview?.overview, !overview.isEmpty {
                    Text(overview).font(VidiFont.body).foregroundStyle(Vidi.ink).lineSpacing(4)
                } else if preview == nil {
                    ProgressView().tint(Vidi.muted).frame(maxWidth: .infinity)
                }

                if let preview {
                    VStack(alignment: .leading, spacing: 10) {
                        people(preview.directorLabel ?? "Director", preview.directors ?? [])
                        people("Cast", preview.cast ?? [])
                    }
                }
            }
            .padding(20)
            .padding(.top, 12)
        }
        .presentationDetents([.medium, .large], selection: $detent)
        .onChange(of: playingTrailer) { _, playing in if playing { withAnimation { detent = .large } } }
        .task {
            preview = try? await model.api.preview(title)
            #if DEBUG
            if UserDefaults.standard.bool(forKey: "vidiPlayTrailer") { playingTrailer = true }
            #endif
        }
    }

    private var actions: some View {
        FlowLayout(spacing: 8, lineSpacing: 8) {
            if let item = libraryItem {
                Button { onOpenTitle?(item.id) } label: { Label("In library", systemImage: "checkmark") }
                    .buttonStyle(TitleActionStyle(isOn: true))
                    .disabled(onOpenTitle == nil)
                    .accessibilityHint("Opens the title page")
            } else if let imdbID = preview?.imdbID, !imdbID.isEmpty {
                Button {
                    adding = true
                    Task { _ = await model.add(imdbID: imdbID); adding = false }
                } label: { Label(adding ? "Adding…" : "Add to library", systemImage: "plus") }
                .buttonStyle(TitleActionStyle())
                .disabled(adding)
            }
            if libraryItem?.isWatched == true {
                Label("Seen", systemImage: "checkmark").font(VidiFont.control).foregroundStyle(Vidi.muted).frame(minHeight: 44)
            } else if let imdbID = preview?.imdbID, !imdbID.isEmpty {
                Button {
                    markingSeen = true
                    Task { _ = await model.addSeen(imdbID: imdbID); markingSeen = false }
                } label: { Label(markingSeen ? "Saving…" : "Mark seen", systemImage: "checkmark") }
                .buttonStyle(TitleActionStyle())
                .disabled(markingSeen)
            }
            if let key = preview?.trailerKey, !key.isEmpty {
                Button { playingTrailer.toggle() } label: { Label("Trailer", systemImage: playingTrailer ? "stop.fill" : "play.fill") }
                    .buttonStyle(TitleActionStyle(isOn: playingTrailer))
            }
            if let imdb = preview?.imdbID, !imdb.isEmpty, let url = URL(string: "https://www.imdb.com/title/\(imdb)/") {
                Link(destination: url) { Label("IMDb", systemImage: "arrow.up.forward") }
                    .buttonStyle(TitleActionStyle())
            }
        }
    }

    @ViewBuilder
    private func people(_ term: String, _ list: [CreditPerson]) -> some View {
        if !list.isEmpty {
            HStack(alignment: .firstTextBaseline, spacing: 14) {
                Text(term).font(VidiFont.label).foregroundStyle(Vidi.quiet).frame(width: 80, alignment: .leading)
                FlowLayout(spacing: 4, lineSpacing: 2) {
                    ForEach(Array(list.enumerated()), id: \.offset) { i, person in
                        Button { onPerson?(PersonRoute(person)) } label: {
                            Text(person.name + (i < list.count - 1 ? "," : ""))
                                .font(VidiFont.label).foregroundStyle(Vidi.ink)
                                .underline(onPerson != nil, color: Vidi.lineStrong)
                                .padding(.vertical, 4)
                        }
                        .buttonStyle(PressStyle())
                        .disabled(onPerson == nil)
                    }
                }
            }
        }
    }
}

// MARK: - Person

/// A director's or actor's page, like the web's /person: portrait, life line, counts and bio,
/// then their titles in your library and their filmography.
struct PersonView: View {
    @EnvironmentObject private var model: LibraryModel
    @Environment(\.openURL) private var openURL
    @Environment(\.horizontalSizeClass) private var sizeClass
    let route: PersonRoute
    @State private var person: VidiPerson?
    @State private var error: String?
    @State private var group = ""
    @State private var bioOpen = false
    @State private var visible = 48
    @State private var preview: SimilarTitle?
    @State private var personRoute: PersonRoute?
    @State private var openTitle: Int?

    private var columns: [GridItem] { [GridItem(.adaptive(minimum: sizeClass == .regular ? 140 : 100), spacing: 12, alignment: .top)] }

    var body: some View {
        ScrollView {
            if let person {
                content(person)
            } else if let error {
                ContentUnavailableView("Couldn’t load this person", systemImage: "person.crop.rectangle", description: Text(error))
                    .padding(.top, 80)
            } else {
                ProgressView().tint(Vidi.muted).padding(.top, 120)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Vidi.ground.ignoresSafeArea())
        .navigationTitle(person?.name ?? route.name)
        .navigationBarTitleDisplayMode(.inline)
        .task(id: route) { await load() }
        .sheet(item: $preview) { title in
            PreviewSheet(title: title, onPerson: { r in after { personRoute = r } }, onOpenTitle: { id in after { openTitle = id } })
                .presentationDragIndicator(.visible)
                .presentationBackground(Vidi.panel)
        }
        .navigationDestination(item: $personRoute) { PersonView(route: $0) }
        .navigationDestination(item: $openTitle) { DetailView(id: $0) }
    }

    private func after(_ action: @escaping () -> Void) {
        preview = nil
        Task { try? await Task.sleep(for: .milliseconds(350)); action() }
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
        VStack(alignment: .leading, spacing: 32) {
            head(p).gutter()
            let library = p.libraryCredits
            if !library.isEmpty {
                VStack(alignment: .leading, spacing: 12) {
                    sectionTitle("In your library", count: library.count)
                    LazyVGrid(columns: columns, alignment: .leading, spacing: 20) {
                        ForEach(library) { credit in libraryCard(credit) }
                    }
                }
                .gutter()
            }
            if !p.groups.isEmpty { filmography(p).gutter() }
        }
        .frame(maxWidth: 1000, alignment: .leading)
        .frame(maxWidth: .infinity)
        .padding(.top, 12)
        .padding(.bottom, 48)
    }

    private func head(_ p: VidiPerson) -> some View {
        VStack(alignment: .leading, spacing: 16) {
            intro(p)
            if let bio = p.biography, !bio.isEmpty {
                VStack(alignment: .leading, spacing: 6) {
                    Text(bio).font(VidiFont.body).foregroundStyle(Vidi.ink).lineSpacing(4)
                        .lineLimit(bioOpen ? nil : 6)
                        .frame(maxWidth: 680, alignment: .leading)
                    if bio.count > 420 {
                        Button(bioOpen ? "Less" : "More") { withAnimation(.easeOut(duration: 0.2)) { bioOpen.toggle() } }
                            .font(VidiFont.label).foregroundStyle(Vidi.muted)
                            .buttonStyle(.plain).frame(minHeight: 44)
                    }
                }
            }
        }
    }

    private func intro(_ p: VidiPerson) -> some View {
        HStack(alignment: .top, spacing: 16) {
            Color.clear.aspectRatio(2 / 3, contentMode: .fit)
                .overlay { RemoteImage(url: model.api.imageURL(p.profile), fallback: p.name) }
                .clipShape(RoundedRectangle(cornerRadius: 8, style: .continuous))
                .hairline(8)
                .frame(width: sizeClass == .regular ? 180 : 116)
            VStack(alignment: .leading, spacing: 8) {
                if let kicker = p.knownForLabel {
                    Text(kicker.uppercased()).font(VidiFont.small).tracking(1).foregroundStyle(Vidi.quiet)
                }
                Text(p.name).font(VidiFont.headline).tracking(-0.8).foregroundStyle(Vidi.ink)
                    .lineLimit(3).minimumScaleFactor(0.7)
                if let life = p.lifeLine { Text(life).font(VidiFont.label).foregroundStyle(Vidi.muted) }
                FlowLayout(spacing: 12, lineSpacing: 4) {
                    stat(p.libraryCredits.count, "in your library")
                    let seen = p.libraryCredits.filter { $0.status == VidiStatus.watched.rawValue }.count
                    if seen > 0 { stat(seen, "watched") }
                    if let imdb = p.imdbID, !imdb.isEmpty, let url = URL(string: "https://www.imdb.com/name/\(imdb)/") {
                        Link(destination: url) { Label("IMDb", systemImage: "arrow.up.forward").font(VidiFont.label) }
                            .foregroundStyle(Vidi.ink)
                    }
                }
                .padding(.top, 2)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    private func stat(_ n: Int, _ label: String) -> some View {
        (Text("\(n)").font(VidiFont.data(14)).foregroundStyle(Vidi.ink) + Text(" \(label)").font(VidiFont.label).foregroundStyle(Vidi.muted))
    }

    private func sectionTitle(_ title: String, count: Int) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Text(title).font(VidiFont.section).foregroundStyle(Vidi.ink)
            Text("\(count)").font(VidiFont.data(13)).foregroundStyle(Vidi.quiet)
        }
    }

    @ViewBuilder
    private func libraryCard(_ credit: PersonCredit) -> some View {
        let tags = [credit.status == VidiStatus.watched.rawValue ? "Watched" : nil,
                    credit.personalRating.map { "★ \($0)" }].compactMap { $0 }
        let card = PreviewCard(title: credit.asPreview, width: nil, tags: tags)
        if let slug = credit.librarySlug, let item = model.item(slug: slug) {
            NavigationLink(value: item.id) { card }.buttonStyle(PressStyle())
        } else {
            Button { preview = credit.asPreview } label: { card }.buttonStyle(PressStyle())
        }
    }

    private func filmography(_ p: VidiPerson) -> some View {
        let groups = p.groups
        let items = groups.first { $0.id == group }?.items ?? []
        return VStack(alignment: .leading, spacing: 14) {
            Text("Filmography").font(VidiFont.section).foregroundStyle(Vidi.ink)
            if groups.count > 1 {
                FlowLayout(spacing: 8, lineSpacing: 0) {
                    ForEach(groups, id: \.id) { g in
                        Button { group = g.id; visible = 48 } label: {
                            HStack(spacing: 6) {
                                Text(g.label)
                                Text("\(g.items.count)").font(VidiFont.data(12)).opacity(0.75)
                            }
                        }
                        .buttonStyle(VidiButtonStyle(kind: .pill, isOn: group == g.id))
                        .accessibilityAddTraits(group == g.id ? .isSelected : [])
                    }
                }
            }
            LazyVGrid(columns: columns, alignment: .leading, spacing: 20) {
                ForEach(items.prefix(visible)) { credit in
                    let tags = [credit.inLibrary ? "In library" : nil, credit.isSeries ? "TV" : nil].compactMap { $0 }
                    Button {
                        if credit.inLibrary, let slug = credit.librarySlug, let item = model.item(slug: slug) { openTitle = item.id }
                        else { preview = credit.asPreview }
                    } label: {
                        VStack(alignment: .leading, spacing: 2) {
                            PreviewCard(title: credit.asPreview, width: nil, tags: tags)
                            if group == "acted", let character = credit.character {
                                Text(character).font(VidiFont.meta).foregroundStyle(Vidi.quiet).lineLimit(1)
                            }
                        }
                    }
                    .buttonStyle(PressStyle())
                }
            }
            if visible < items.count {
                Button("Show more (\(items.count - visible))") { visible += 48 }
                    .buttonStyle(VidiButtonStyle(fill: true))
            }
        }
    }
}
