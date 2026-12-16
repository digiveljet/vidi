import Foundation

/// Everything on a title page that isn't the library row itself.
@MainActor
final class DetailModel: ObservableObject {
    @Published var providers: Providers?
    @Published var trailerKey: String?
    @Published var similar: [SimilarTitle] = []
    @Published var seasons: [Season] = []
    @Published var episodes: [Episode] = []
    @Published var activeSeason = 1
    @Published var seasonsLoading = false

    var seasonEpisodes: [Episode] { episodes.filter { $0.season == activeSeason } }
    var watchedCount: Int { episodes.filter(\.watched).count }

    func load(_ item: VidiItem, api: VidiAPI) async {
        async let providers = try? api.providers(item.id)
        async let trailer = try? api.trailerKey(item.id)
        async let similar = try? api.similar(item.id)
        if item.isSeries { await loadSeasons(item.id, api: api) }
        self.providers = await providers
        self.trailerKey = (await trailer) ?? nil
        self.similar = (await similar) ?? []
    }

    /// Like the web: fetch any season TMDB hasn't stored yet, then load every episode.
    private func loadSeasons(_ id: Int, api: VidiAPI) async {
        seasonsLoading = true
        defer { seasonsLoading = false }
        guard var seasons = try? await api.seasons(id) else { return }
        for s in seasons where s.episodesStored == 0 { try? await api.fetchSeason(id, season: s.seasonNumber) }
        if seasons.contains(where: { $0.episodesStored == 0 }), let refreshed = try? await api.seasons(id) { seasons = refreshed }
        self.seasons = seasons
        episodes = (try? await api.episodes(id)) ?? []
        activeSeason = seasons.first(where: { $0.episodesWatched < $0.episodesStored })?.seasonNumber ?? seasons.first?.seasonNumber ?? 1
    }

    /// "Show other suggestions": the server picks a fresh set each time.
    func refreshSimilar(_ itemID: Int, api: VidiAPI) async {
        if let fresh = try? await api.similar(itemID), !fresh.isEmpty { similar = fresh }
    }

    /// Reloads episodes and season counts, e.g. after Watched marked a whole series.
    func reloadEpisodes(_ itemID: Int, api: VidiAPI) async {
        if let seasons = try? await api.seasons(itemID) { self.seasons = seasons }
        if let episodes = try? await api.episodes(itemID) { self.episodes = episodes }
    }

    /// Returns true when every stored episode is now watched.
    func toggle(_ episode: Episode, itemID: Int, api: VidiAPI) async -> Bool {
        guard let i = episodes.firstIndex(where: { $0.id == episode.id }) else { return false }
        let watched = !episodes[i].watched
        episodes[i].watched = watched
        adjustSeason(episode.season, by: watched ? 1 : -1)
        do {
            try await api.setEpisode(itemID, season: episode.season, episode: episode.episode, watched: watched)
        } catch {
            episodes[i].watched = !watched
            adjustSeason(episode.season, by: watched ? -1 : 1)
        }
        return allWatched
    }

    func markSeason(_ watched: Bool, itemID: Int, api: VidiAPI) async -> Bool {
        let season = activeSeason
        let before = episodes
        for i in episodes.indices where episodes[i].season == season { episodes[i].watched = watched }
        syncSeasonCounts()
        do { try await api.setSeason(itemID, season: season, watched: watched) } catch { episodes = before; syncSeasonCounts() }
        return allWatched
    }

    private var allWatched: Bool { !episodes.isEmpty && episodes.allSatisfy(\.watched) }

    private func adjustSeason(_ number: Int, by delta: Int) {
        if let s = seasons.firstIndex(where: { $0.seasonNumber == number }) { seasons[s].episodesWatched += delta }
    }

    private func syncSeasonCounts() {
        for s in seasons.indices {
            seasons[s].episodesWatched = episodes.filter { $0.season == seasons[s].seasonNumber && $0.watched }.count
        }
    }
}
