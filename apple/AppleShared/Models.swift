import Foundation
#if os(iOS)
import UIKit
#endif

// Shared by the Apple TV (apple/tvOS/) and iPhone/iPad (apple/iOS/) apps.

/// The kind of device the app runs on, for messages such as "this iPhone can't reach…".
@MainActor
enum VidiDevice {
    static var name: String {
        #if os(tvOS)
        "Apple TV"
        #else
        UIDevice.current.userInterfaceIdiom == .pad ? "iPad" : "iPhone"
        #endif
    }
}

// MARK: - Library item

struct VidiItem: Decodable, Identifiable, Equatable {
    let id: Int
    let title: String
    let imdbID: String?
    let year: String?
    let type: String?
    /// Absolute TMDB URL, or a path such as `/posters/x.jpg` served by Vidi itself.
    var poster: String?
    var posterSmall: String?
    var status: String?
    var personalRating: Double?
    var watchNext: Bool
    var notes: String?
    let imdbRating: String?
    let rtScore: String?
    let rtAudience: String?
    let metascore: String?
    /// Letterboxd average out of 5.
    let letterboxd: String?
    let trakt: String?
    let runtime: String?
    let genre: String?
    let plot: String?
    let director: String?
    let actors: String?
    let releaseDate: String?
    let slug: String?

    enum CodingKeys: String, CodingKey {
        case id, title, year, type, status, poster, notes, runtime, genre, plot, director, actors, metascore, letterboxd, trakt, slug
        case imdbID = "imdb_id"
        case rtAudience = "rt_audience"
        case posterSmall = "poster_sm"
        case personalRating = "personal_rating"
        case watchNext = "watch_next"
        case imdbRating = "imdb_rating"
        case rtScore = "rt_score"
        case releaseDate = "release_date"
    }

    // SQLite columns are loosely typed, so one odd row must not fail the whole library.
    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(Int.self, forKey: .id)
        title = try c.decode(String.self, forKey: .title)
        imdbID = c.text(.imdbID)
        year = c.text(.year)
        type = c.text(.type)
        poster = c.text(.poster)
        posterSmall = c.text(.posterSmall)
        status = c.text(.status)
        personalRating = (try? c.decodeIfPresent(Double.self, forKey: .personalRating)) ?? c.text(.personalRating).flatMap(Double.init)
        if personalRating == 0 { personalRating = nil }
        watchNext = ((try? c.decodeIfPresent(Int.self, forKey: .watchNext)) ?? 0) != 0
            || ((try? c.decodeIfPresent(Bool.self, forKey: .watchNext)) ?? false)
        notes = c.text(.notes)
        imdbRating = c.text(.imdbRating)
        rtScore = c.text(.rtScore)
        rtAudience = c.text(.rtAudience)
        metascore = c.text(.metascore)
        letterboxd = c.text(.letterboxd)
        trakt = c.text(.trakt)
        runtime = c.text(.runtime)
        genre = c.text(.genre)
        plot = c.text(.plot)
        director = c.text(.director)
        actors = c.text(.actors)
        releaseDate = c.text(.releaseDate)
        slug = c.text(.slug)
    }

    var isSeries: Bool { type == "series" }
    var kindLabel: String { isSeries ? "TV series" : "Movie" }

    var isUpcoming: Bool {
        guard let releaseDate, let date = Self.dayFormatter.date(from: String(releaseDate.prefix(10))) else { return false }
        return date > Date()
    }

    /// A title is watched or not (the server folds any older status into not watched).
    var isWatched: Bool { status == VidiStatus.watched.rawValue }
    var statusLabel: String { isWatched ? VidiStatus.watched.label : VidiStatus.wantToWatch.label }

    /// Every score the web title page shows, in its order, with the value as displayed.
    var scores: [(label: String, short: String, value: String)] {
        [("IMDb", "IMDb", imdbRating), ("Rotten Tomatoes", "RT", rtScore), ("RT audience", "RT aud.", rtAudience),
         ("Metacritic", "MC", metascore), ("Letterboxd", "LB", letterboxd.map { "\($0)/5" }), ("Trakt", "Trakt", trakt)]
            .compactMap { label, short, value in value.map { (label, short, $0) } }
    }
    var castNames: [String] { Self.names(actors) }
    var directorNames: [String] { Self.names(director) }

    private static func names(_ s: String?) -> [String] {
        (s ?? "").split(separator: ",").map { $0.trimmingCharacters(in: .whitespaces) }.filter { !$0.isEmpty }
    }

    private static let dayFormatter: DateFormatter = {
        let f = DateFormatter(); f.dateFormat = "yyyy-MM-dd"; f.locale = Locale(identifier: "en_US_POSIX"); return f
    }()
}

/// As on the web, a title is either watched or not.
enum VidiStatus: String, CaseIterable, Identifiable {
    case wantToWatch = "want_to_watch", watched
    var id: String { rawValue }
    var label: String { self == .watched ? "Watched" : "Not watched" }
}

private extension KeyedDecodingContainer {
    /// A string value, tolerating numbers, and treating "", "N/A" and null as missing.
    func text(_ key: Key) -> String? {
        var value: String?
        if let s = try? decodeIfPresent(String.self, forKey: key) { value = s }
        else if let i = try? decodeIfPresent(Int.self, forKey: key) { value = String(i) }
        else if let d = try? decodeIfPresent(Double.self, forKey: key) { value = String(d) }
        guard let v = value?.trimmingCharacters(in: .whitespacesAndNewlines), !v.isEmpty, v != "N/A" else { return nil }
        return v
    }
}

// MARK: - Detail data

struct Provider: Decodable, Hashable {
    let id: String?
    let name: String
    let logo: String?
    /// Links into the service's app for this title (from JustWatch, Finland only):
    /// `tvos`/`ios` are app links such as `nflx://…` or universal links, `web` the page.
    let web: String?
    let ios: String?
    let tvos: String?
    var logoURL: URL? { logo.flatMap { URL(string: "https://image.tmdb.org/t/p/w154" + $0) } }

    /// Links to try in order on this platform: the app link first, then the web page
    /// (which opens the app through a universal link where the app supports one).
    var watchURLs: [URL] {
        #if os(tvOS)
        // Without a link for this title, Apple's own services can still open the TV app.
        let candidates = [tvos, web, tvos == nil && web == nil && isAppleTV ? "com.apple.tv://" : nil]
        #else
        let candidates = [ios, web]
        #endif
        var seen = Set<String>()
        return candidates
            .compactMap { $0?.trimmingCharacters(in: .whitespacesAndNewlines) }
            .filter { !$0.isEmpty && seen.insert($0).inserted }
            .compactMap(URL.init(string:))
            .filter { url in
                guard let scheme = url.scheme?.lowercased() else { return false }
                return !["http", "javascript", "data", "file"].contains(scheme)
            }
    }

    /// Apple TV (the service) and the Apple TV Store, not the channels sold inside Prime Video.
    var isAppleTV: Bool {
        let n = name.lowercased()
        return n.hasPrefix("apple tv") && !n.contains("channel")
    }

    /// Netflix starts on its home or profile screen when it wasn't already running,
    /// and drops the title link (seen on tvOS). Choosing it again then works.
    var dropsLinkOnColdStart: Bool { name.lowercased().contains("netflix") }
}

struct CountryProviders: Decodable, Hashable {
    let country: String
    let flag: String?
    let flatrate: [Provider]?
    let rent: [Provider]?
}

struct Providers: Decodable {
    let flag: String?
    let providers: [Provider]?
    let rent: [Provider]?
    let other: [CountryProviders]?
    let source: String?
    let updatedAt: String?

    enum CodingKeys: String, CodingKey {
        case flag, providers, rent, other, source
        case updatedAt = "updated_at"
    }

    var stream: [Provider] { providers ?? [] }

    /// "6 Dec 2026", like the web's source line.
    var updatedLabel: String? {
        guard let updatedAt, let date = ISO8601DateFormatter().date(from: updatedAt) else { return nil }
        return date.formatted(.dateTime.day().month(.abbreviated).year())
    }
    var rental: [Provider] { rent ?? [] }
    var elsewhere: [CountryProviders] { (other ?? []).filter { !($0.flatrate ?? []).isEmpty || !($0.rent ?? []).isEmpty } }
}

struct Season: Decodable, Identifiable {
    let seasonNumber: Int
    let name: String?
    let episodeCount: Int?
    let episodesStored: Int
    var episodesWatched: Int
    var id: Int { seasonNumber }

    enum CodingKeys: String, CodingKey {
        case name
        case seasonNumber = "season_number"
        case episodeCount = "episode_count"
        case episodesStored = "episodes_stored"
        case episodesWatched = "episodes_watched"
    }
}

struct Episode: Decodable, Identifiable {
    let id: Int
    let season: Int
    let episode: Int
    let title: String?
    let airDate: String?
    let overview: String?
    let runtime: Int?
    let stillPath: String?
    var watched: Bool

    enum CodingKeys: String, CodingKey {
        case id, season, episode, title, overview, runtime, watched
        case airDate = "air_date"
        case stillPath = "still_path"
    }

    var displayTitle: String { (title?.isEmpty == false ? title : nil) ?? "Episode \(episode)" }
}

/// A TMDB recommendation ("More like this"); not necessarily in the library.
struct SimilarTitle: Decodable, Identifiable, Hashable {
    let tmdbID: Int
    let title: String
    let year: String?
    let poster: String?
    let rating: String?
    let mediaType: String
    var id: Int { tmdbID }

    enum CodingKeys: String, CodingKey {
        case title, year, poster, rating
        case tmdbID = "tmdb_id"
        case mediaType = "media_type"
    }

    init(tmdbID: Int, title: String, year: String?, poster: String?, rating: String?, mediaType: String) {
        self.tmdbID = tmdbID; self.title = title; self.year = year; self.poster = poster; self.rating = rating; self.mediaType = mediaType
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        tmdbID = try c.decode(Int.self, forKey: .tmdbID)
        title = try c.decode(String.self, forKey: .title)
        year = try? c.decodeIfPresent(String.self, forKey: .year)
        poster = try? c.decodeIfPresent(String.self, forKey: .poster)
        rating = (try? c.decodeIfPresent(String.self, forKey: .rating))
            ?? (try? c.decodeIfPresent(Double.self, forKey: .rating)).map { String(format: "%.1f", $0) }
        mediaType = try c.decode(String.self, forKey: .mediaType)
    }
}

/// A film or series found on OMDb when adding a title. Search results carry only the first five fields.
struct OMDbTitle: Decodable, Identifiable, Hashable {
    let imdbID: String
    let title: String
    let year: String?
    let type: String?
    let poster: String?
    let runtime: String?
    let genre: String?
    let plot: String?
    let director: String?
    let actors: String?
    let imdbRating: String?
    var id: String { imdbID }

    enum CodingKeys: String, CodingKey {
        case imdbID, imdbRating
        case title = "Title", year = "Year", type = "Type", poster = "Poster", runtime = "Runtime"
        case genre = "Genre", plot = "Plot", director = "Director", actors = "Actors"
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        imdbID = try c.decode(String.self, forKey: .imdbID)
        title = try c.decode(String.self, forKey: .title)
        year = c.text(.year)
        type = c.text(.type)
        poster = c.text(.poster)
        runtime = c.text(.runtime)
        genre = c.text(.genre)
        plot = c.text(.plot)
        director = c.text(.director)
        actors = c.text(.actors)
        imdbRating = c.text(.imdbRating)
    }

    var kindLabel: String { type == "series" ? "TV series" : "Movie" }
}

/// A person named on a title page or preview. `id` is TMDB's; without it the server looks the name up.
struct CreditPerson: Decodable, Hashable {
    let id: Int?
    let name: String
}

/// Where a person page comes from: a TMDB person id, or only a credited name (OMDb strings).
struct PersonRoute: Hashable {
    let id: Int?
    let name: String
    init(_ person: CreditPerson) { id = person.id; name = person.name }
    init(name: String) { id = nil; self.name = name }
}

struct VidiPerson: Decodable {
    let id: Int
    let slug: String?
    let name: String
    let profile: String?
    let biography: String?
    let birthday: String?
    let deathday: String?
    let placeOfBirth: String?
    let knownFor: String?
    let imdbID: String?
    let credits: [PersonCredit]

    enum CodingKeys: String, CodingKey {
        case id, slug, name, profile, biography, birthday, deathday, credits
        case placeOfBirth = "place_of_birth"
        case knownFor = "known_for"
        case imdbID = "imdb_id"
    }

    /// "Director", "Actor"… for the kicker over the name.
    var knownForLabel: String? {
        guard let knownFor, !knownFor.isEmpty else { return nil }
        return ["Directing": "Director", "Acting": "Actor", "Writing": "Writer", "Production": "Producer"][knownFor] ?? knownFor
    }

    /// "1970–2020 · London" or "Born 1970 · London".
    var lifeLine: String? {
        var parts: [String] = []
        let born = birthday.flatMap { $0.count >= 4 ? String($0.prefix(4)) : nil }
        if let born, let deathday, deathday.count >= 4 { parts.append("\(born)–\(deathday.prefix(4))") }
        else if let born { parts.append("Born \(born)") }
        if let placeOfBirth, !placeOfBirth.isEmpty { parts.append(placeOfBirth) }
        return parts.isEmpty ? nil : parts.joined(separator: " · ")
    }

    var libraryCredits: [PersonCredit] { credits.filter(\.inLibrary) }

    /// Directed / Acting / Writing, known-for department first (like the web's creditGroups).
    var groups: [(id: String, label: String, items: [PersonCredit])] {
        var g: [(id: String, label: String, items: [PersonCredit])] = [
            ("directed", "Directed", credits.filter(\.directed)),
            ("acted", "Acting", credits.filter(\.acted)),
            ("wrote", "Writing", credits.filter { $0.wrote && !$0.directed }),
        ].filter { !$0.items.isEmpty }
        if knownFor == "Acting", let i = g.firstIndex(where: { $0.id == "acted" }) { g.insert(g.remove(at: i), at: 0) }
        return g
    }
}

struct PersonCredit: Decodable, Identifiable, Hashable {
    let tmdbID: Int
    let mediaType: String
    let title: String
    let year: String?
    let poster: String?
    let rating: Double?
    let voteCount: Double?
    let character: String?
    let jobs: [String]?
    let directed: Bool
    let acted: Bool
    let wrote: Bool
    let inLibrary: Bool
    let librarySlug: String?
    let status: String?
    let personalRating: Int?
    var id: String { "\(mediaType)-\(tmdbID)" }

    enum CodingKeys: String, CodingKey {
        case title, year, poster, rating, character, jobs, directed, acted, wrote, status
        case tmdbID = "tmdb_id"
        case mediaType = "media_type"
        case voteCount = "vote_count"
        case inLibrary = "in_library"
        case librarySlug = "library_slug"
        case personalRating = "personal_rating"
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        tmdbID = try c.decode(Int.self, forKey: .tmdbID)
        mediaType = try c.decode(String.self, forKey: .mediaType)
        title = try c.decode(String.self, forKey: .title)
        year = (try? c.decodeIfPresent(String.self, forKey: .year)).flatMap { $0.isEmpty ? nil : $0 }
        poster = (try? c.decodeIfPresent(String.self, forKey: .poster)).flatMap { $0.isEmpty ? nil : $0 }
        rating = try? c.decodeIfPresent(Double.self, forKey: .rating)
        voteCount = try? c.decodeIfPresent(Double.self, forKey: .voteCount)
        character = (try? c.decodeIfPresent(String.self, forKey: .character)).flatMap { $0.isEmpty ? nil : $0 }
        jobs = try? c.decodeIfPresent([String].self, forKey: .jobs)
        directed = (try? c.decodeIfPresent(Bool.self, forKey: .directed)) ?? false
        acted = (try? c.decodeIfPresent(Bool.self, forKey: .acted)) ?? false
        wrote = (try? c.decodeIfPresent(Bool.self, forKey: .wrote)) ?? false
        inLibrary = (try? c.decodeIfPresent(Bool.self, forKey: .inLibrary)) ?? false
        librarySlug = try? c.decodeIfPresent(String.self, forKey: .librarySlug)
        status = try? c.decodeIfPresent(String.self, forKey: .status)
        personalRating = try? c.decodeIfPresent(Int.self, forKey: .personalRating)
    }

    var isSeries: Bool { mediaType == "tv" }
    /// TMDB's rating, shown only with 20 or more votes (as on the web).
    var shownRating: String? {
        guard let rating, rating > 0, (voteCount ?? 0) >= 20 else { return nil }
        return String(format: "%.1f", rating)
    }

    /// "2019 · Self" style meta line; the role depends on the filmography group shown.
    func meta(group: String) -> String {
        var bits = [year ?? "Announced"]
        if group == "acted", let character { bits.append(character) }
        else if let jobs, !jobs.isEmpty, !acted { bits.append(jobs.joined(separator: ", ")) }
        return bits.joined(separator: " · ")
    }

    var asPreview: SimilarTitle {
        SimilarTitle(tmdbID: tmdbID, title: title, year: year, poster: poster, rating: shownRating, mediaType: mediaType)
    }
}

struct TMDBPreview: Decodable {
    let title: String?
    let year: String?
    let overview: String?
    let poster: String?
    let rating: String?
    let genres: [String]?
    let runtime: Int?
    let trailerKey: String?
    let imdbID: String?
    let directors: [CreditPerson]?
    let cast: [CreditPerson]?
    let directorLabel: String?

    enum CodingKeys: String, CodingKey {
        case title, year, overview, poster, rating, genres, runtime, directors, cast
        case trailerKey = "trailer_key"
        case imdbID = "imdb_id"
        case directorLabel = "director_label"
    }
}

// MARK: - API

struct VidiAPI {
    static let serverURLKey = "vidiServerURL"

    /// The person's own Vidi server, set on first launch (there is no built-in server).
    /// Can be overridden with the launch argument `-vidiServerURL <url>`.
    var baseURL: URL? = UserDefaults.standard.string(forKey: VidiAPI.serverURLKey).flatMap(URL.init(string:))
    /// A device token from Vidi → Settings. Empty when the server has no sign-in.
    var token = VidiKeychain.token

    private func request(_ path: String, query: [URLQueryItem] = [], method: String = "GET", json: [String: Any]? = nil) throws -> URLRequest {
        guard let baseURL else { throw VidiAPIError.notConfigured }
        var components = URLComponents(url: baseURL.appendingPathComponent(path), resolvingAgainstBaseURL: false)!
        if !query.isEmpty { components.queryItems = query }
        var request = URLRequest(url: components.url!)
        request.httpMethod = method
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        if !token.isEmpty { request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization") }
        if let json {
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
            request.httpBody = try JSONSerialization.data(withJSONObject: json)
        }
        return request
    }

    private func perform(_ request: URLRequest) async throws -> Data {
        let (data, response) = try await URLSession.shared.data(for: request)
        guard let http = response as? HTTPURLResponse else { throw VidiAPIError.invalidResponse }
        guard (200..<300).contains(http.statusCode) else { throw VidiAPIError.http(http.statusCode) }
        return data
    }

    private func get<T: Decodable>(_ type: T.Type, _ path: String, query: [URLQueryItem] = []) async throws -> T {
        try JSONDecoder().decode(T.self, from: try await perform(request(path, query: query)))
    }

    @discardableResult
    private func send(_ method: String, _ path: String, json: [String: Any] = [:]) async throws -> Data {
        try await perform(request(path, method: method, json: json))
    }

    func items(query: String = "") async throws -> [VidiItem] {
        var q = [
            URLQueryItem(name: "status", value: "want_to_watch,watched"),
            URLQueryItem(name: "sort", value: "date_added"),
            URLQueryItem(name: "order", value: "desc"),
        ]
        if !query.isEmpty { q.append(URLQueryItem(name: "q", value: query)) }
        return try await get([VidiItem].self, "api/items", query: q)
    }

    func item(_ id: Int) async throws -> VidiItem { try await get(VidiItem.self, "api/items/\(id)") }

    func update(_ id: Int, _ fields: [String: Any]) async throws { try await send("PATCH", "api/items/\(id)", json: fields) }

    /// Films and series to add, newest first.
    func searchTitles(_ query: String) async throws -> [OMDbTitle] {
        struct Response: Decodable { let Search: [OMDbTitle] }
        // The keyboard types curly quotes; OMDb's titles use straight ones.
        let query = query.replacing(/[‘’]/, with: "'").replacing(/[“”]/, with: "\"")
        let found = try await get(Response.self, "api/search", query: [URLQueryItem(name: "q", value: query)]).Search
        // OMDb can repeat a title across its result pages.
        var seen = Set<String>()
        return found.filter { seen.insert($0.imdbID).inserted }
            .sorted { Int($0.year?.prefix(4) ?? "") ?? 0 > Int($1.year?.prefix(4) ?? "") ?? 0 }
    }

    func titleDetails(imdbID: String) async throws -> OMDbTitle {
        try await get(OMDbTitle.self, "api/search-preview", query: [URLQueryItem(name: "imdb_id", value: imdbID)])
    }

    /// Adds a title by IMDb ID; returns the new library id.
    func add(imdbID: String) async throws -> Int? {
        let data = try await send("POST", "api/items", json: ["imdb_id": imdbID])
        return (try? JSONSerialization.jsonObject(with: data) as? [String: Any])?["id"] as? Int
    }

    func delete(_ id: Int) async throws { try await send("DELETE", "api/items/\(id)") }

    /// Replaces a title's poster with a JPEG; returns the new poster paths.
    func uploadPoster(_ id: Int, jpeg: Data) async throws -> (poster: String?, posterSmall: String?) {
        var req = try request("api/items/\(id)/poster", method: "POST")
        let boundary = "vidi-\(UUID().uuidString)"
        req.setValue("multipart/form-data; boundary=\(boundary)", forHTTPHeaderField: "Content-Type")
        var body = Data()
        body.append(Data("--\(boundary)\r\nContent-Disposition: form-data; name=\"poster\"; filename=\"poster.jpg\"\r\nContent-Type: image/jpeg\r\n\r\n".utf8))
        body.append(jpeg)
        body.append(Data("\r\n--\(boundary)--\r\n".utf8))
        req.httpBody = body
        let data = try await perform(req)
        let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any]
        return (json?["poster"] as? String, json?["poster_sm"] as? String)
    }

    func person(_ route: PersonRoute) async throws -> VidiPerson {
        if let id = route.id { return try await get(VidiPerson.self, "api/person/\(id)") }
        return try await get(VidiPerson.self, "api/person", query: [URLQueryItem(name: "name", value: route.name)])
    }

    func providers(_ id: Int, country: String = "FI") async throws -> Providers {
        try await get(Providers.self, "api/items/\(id)/providers", query: [URLQueryItem(name: "country", value: country)])
    }

    func trailerKey(_ id: Int) async throws -> String? {
        struct Trailer: Decodable { let key: String? }
        return try await get(Trailer.self, "api/items/\(id)/trailer").key
    }

    func similar(_ id: Int) async throws -> [SimilarTitle] { try await get([SimilarTitle].self, "api/items/\(id)/similar") }

    func preview(_ title: SimilarTitle) async throws -> TMDBPreview {
        try await get(TMDBPreview.self, "api/tmdb-preview/\(title.mediaType)/\(title.tmdbID)")
    }

    func seasons(_ id: Int) async throws -> [Season] { try await get([Season].self, "api/episodes/\(id)/seasons") }
    func episodes(_ id: Int) async throws -> [Episode] { try await get([Episode].self, "api/episodes/\(id)") }
    func fetchSeason(_ id: Int, season: Int) async throws { try await send("POST", "api/episodes/\(id)/fetch/\(season)") }
    func setEpisode(_ id: Int, season: Int, episode: Int, watched: Bool) async throws {
        try await send("PATCH", "api/episodes/\(id)/\(season)/\(episode)", json: ["watched": watched])
    }
    func setSeason(_ id: Int, season: Int, watched: Bool) async throws {
        try await send("PATCH", "api/episodes/\(id)/season/\(season)", json: ["watched": watched])
    }

    /// Resolves relative Vidi poster paths against the server.
    func imageURL(_ raw: String?) -> URL? {
        guard let raw = raw?.trimmingCharacters(in: .whitespaces), !raw.isEmpty, raw != "N/A",
              let url = URL(string: raw, relativeTo: baseURL)?.absoluteURL,
              url.scheme == "https" || url.scheme == "http" else { return nil }
        return url
    }

    /// Fetches image bytes. The bearer token is sent only to the Vidi server itself, never to TMDB or other hosts.
    func imageData(from url: URL) async throws -> Data {
        var request = URLRequest(url: url)
        if isVidiOrigin(url), !token.isEmpty {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        return try await perform(request)
    }

    private func isVidiOrigin(_ url: URL) -> Bool {
        guard let baseURL else { return false }
        return url.scheme == baseURL.scheme && url.host?.lowercased() == baseURL.host?.lowercased() && url.port == baseURL.port
    }
}

enum VidiAPIError: LocalizedError {
    case invalidResponse
    case notConfigured
    case http(Int)

    var errorDescription: String? {
        switch self {
        case .invalidResponse: return "The Vidi server returned an invalid response."
        case .notConfigured: return "Connect to your Vidi in Settings."
        case .http(401): return "Vidi rejected the device token. Create a new one in Vidi on the web (Settings → Apple TV and other devices) and add it in Settings."
        case .http(let status): return "Vidi returned HTTP \(status)."
        }
    }
}

// MARK: - Library state

enum LibraryFilter: String, CaseIterable, Identifiable {
    case all, movies, series, notWatched, watched
    var id: String { rawValue }
    var label: String {
        switch self {
        case .all: "All"
        case .movies: "Movies"
        case .series: "Series"
        case .notWatched: "Not watched"
        case .watched: "Watched"
        }
    }
    func matches(_ item: VidiItem) -> Bool {
        switch self {
        case .all: true
        case .movies: !item.isSeries
        case .series: item.isSeries
        case .notWatched: !item.isWatched
        case .watched: item.isWatched
        }
    }
}

@MainActor
final class LibraryModel: ObservableObject {
    @Published private(set) var items: [VidiItem] = []
    @Published private(set) var isLoading = false
    @Published private(set) var api = VidiAPI()
    @Published var error: String?
    @Published var filter: LibraryFilter = .all

    @Published private(set) var searchResults: [VidiItem] = []
    /// Titles fetched on their own (a title page opened before the library list arrived).
    @Published private var loose: [Int: VidiItem] = [:]
    @Published private(set) var isSearching = false
    @Published var searchError: String?

    /// A title to open, set when the app is opened from a `vidi://title/<id>` link (the tvOS Top Shelf).
    @Published var pendingOpenID: Int?

    /// A short confirmation or error shown at the bottom of the screen.
    @Published var toast: String?
    private var toastTask: Task<Void, Never>?

    init() {
        // Builds before the Top Shelf kept the server address only in UserDefaults; mirror it
        // into the shared keychain so the tvOS Top Shelf extension can reach Vidi too.
        if let url = api.baseURL?.absoluteString, VidiKeychain.serverURL != url { VidiKeychain.serverURL = url }
        #if DEBUG
        // Simulator convenience: `SIMCTL_CHILD_VIDI_TOKEN=... xcrun simctl launch ...` stores the token
        // in the Keychain once, instead of typing a long JWT on the tvOS keyboard. Never logged.
        if let token = ProcessInfo.processInfo.environment["VIDI_TOKEN"].map(VidiKeychain.normalize),
           !token.isEmpty, token != VidiKeychain.token {
            VidiKeychain.token = token
            api = VidiAPI(baseURL: api.baseURL, token: token)
        }
        #endif
    }

    /// Watch next, newest first (the list is already sorted by date added).
    var watchNext: [VidiItem] { items.filter(\.watchNext) }
    var filteredItems: [VidiItem] { items.filter(filter.matches) }

    func item(_ id: Int) -> VidiItem? {
        items.first { $0.id == id } ?? searchResults.first { $0.id == id } ?? loose[id]
    }

    func item(slug: String) -> VidiItem? { items.first { $0.slug == slug } }

    func isInLibrary(imdbID: String?) -> Bool {
        guard let imdbID else { return false }
        return items.contains { $0.imdbID == imdbID }
    }

    /// Handles `vidi://title/<id>`, the link the tvOS Top Shelf opens. Returns false for anything else.
    @discardableResult
    func open(_ url: URL) -> Bool {
        guard url.scheme == "vidi", url.host == "title", let id = Int(url.lastPathComponent), id > 0 else { return false }
        pendingOpenID = id
        return true
    }

    /// False until the person has connected to their own Vidi server.
    var isConfigured: Bool { api.baseURL != nil }

    /// Loads the library. `quietly` skips the loading state (pull to refresh shows its own
    /// spinner, background refreshes show none) and keeps the current list on failure.
    /// The list is only replaced when something changed, so focus and scroll stay put.
    func load(quietly: Bool = false) async {
        guard isConfigured else { return }
        if !quietly { isLoading = true }
        defer { if !quietly { isLoading = false } }
        do {
            let fresh = try await api.items()
            if fresh != items { items = fresh }
            error = nil
        } catch is CancellationError {
        } catch let error as URLError where error.code == .cancelled {
        } catch {
            if !quietly || items.isEmpty { self.error = error.localizedDescription }
        }
    }

    /// Fetches one title from the server (when its page opens) and returns the freshest copy.
    func refresh(_ id: Int) async -> VidiItem? {
        if let fresh = try? await api.item(id) { replace(fresh) }
        return item(id)
    }

    private func replace(_ item: VidiItem) {
        var found = false
        if let i = items.firstIndex(where: { $0.id == item.id }) { items[i] = item; found = true }
        if let i = searchResults.firstIndex(where: { $0.id == item.id }) { searchResults[i] = item; found = true }
        if !found || loose[item.id] != nil { loose[item.id] = item }
    }

    /// Optimistically changes a title and rolls back if the server refuses.
    @discardableResult
    func update(_ id: Int, status: VidiStatus? = nil, rating: Int? = nil, watchNext: Bool? = nil, notes: String? = nil,
                message: String? = nil) async -> Bool {
        guard var item = item(id) else { return false }
        let previous = item
        var fields: [String: Any] = [:]
        if let status { item.status = status.rawValue; fields["status"] = status.rawValue }
        if let rating { item.personalRating = rating == 0 ? nil : Double(rating); fields["personal_rating"] = rating }
        if let watchNext { item.watchNext = watchNext; fields["watch_next"] = watchNext ? 1 : 0 }
        if let notes {
            let trimmed = notes.trimmingCharacters(in: .whitespacesAndNewlines)
            item.notes = trimmed.isEmpty ? nil : trimmed
            fields["notes"] = trimmed
        }
        replace(item)
        do {
            try await api.update(id, fields)
            if let message { show(message) }
            return true
        } catch {
            replace(previous)
            show("Couldn’t save the change. \(error.localizedDescription)")
            return false
        }
    }

    /// Removes a title from the library. Returns true when the server deleted it.
    func delete(_ id: Int) async -> Bool {
        do {
            try await api.delete(id)
            items.removeAll { $0.id == id }
            searchResults.removeAll { $0.id == id }
            loose[id] = nil
            show("Title deleted.")
            return true
        } catch {
            show("Couldn’t delete this title. \(error.localizedDescription)")
            return false
        }
    }

    /// Uploads a new poster and shows it at once (a cache-busting query makes the image reload).
    func uploadPoster(_ id: Int, jpeg: Data) async {
        do {
            let paths = try await api.uploadPoster(id, jpeg: jpeg)
            guard var item = item(id) else { return }
            let stamp = "?t=\(Int(Date().timeIntervalSince1970))"
            item.poster = paths.poster.map { $0 + stamp } ?? item.poster
            item.posterSmall = paths.posterSmall.map { $0 + stamp } ?? item.posterSmall
            replace(item)
            show("Poster updated.")
        } catch {
            show("Couldn’t update the poster. Try another image.")
        }
    }

    /// Adds a title and marks it watched ("Mark seen" in a preview).
    func addSeen(imdbID: String) async -> Bool {
        do {
            var id = items.first(where: { $0.imdbID == imdbID })?.id
            if id == nil { id = try await api.add(imdbID: imdbID) }
            guard let id else { throw VidiAPIError.invalidResponse }
            try await api.update(id, ["status": VidiStatus.watched.rawValue])
            await load(quietly: true)
            show("Marked as seen.")
            return true
        } catch {
            show("Couldn’t mark this title as seen. \(error.localizedDescription)")
            return false
        }
    }

    // MARK: Watch links

    /// The service last opened from a title page, to offer a retry if it lands on its home screen.
    private var openedWatchLink: (provider: Provider, at: Date)?

    /// Call just before opening a service's link (its completion can arrive after the app is back),
    /// and with nil when the link didn't open.
    func openingWatchLink(_ provider: Provider?) { openedWatchLink = provider.map { ($0, Date()) } }

    /// Called when the app comes back to the foreground.
    func returnedToForeground() {
        defer { openedWatchLink = nil }
        guard let opened = openedWatchLink, opened.provider.dropsLinkOnColdStart,
              Date().timeIntervalSince(opened.at) < 180 else { return }
        show("Landed on \(opened.provider.name)’s home screen? Choose \(opened.provider.name) again. It opens the title once the app is running.")
    }

    func add(imdbID: String) async -> Bool {
        do {
            _ = try await api.add(imdbID: imdbID)
            await load()
            show("Added to your library.")
            return true
        } catch {
            show("Couldn’t add this title. \(error.localizedDescription)")
            return false
        }
    }

    func show(_ message: String) {
        toast = message
        toastTask?.cancel()
        toastTask = Task { [weak self] in
            try? await Task.sleep(for: .seconds(3))
            if !Task.isCancelled { self?.toast = nil }
        }
    }

    func search(_ query: String) async {
        let query = query.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !query.isEmpty else {
            searchResults = []
            searchError = nil
            return
        }
        isSearching = true
        defer { isSearching = false }
        do {
            let results = try await api.items(query: query)
            try Task.checkCancellation()
            searchResults = results
            searchError = nil
        } catch is CancellationError {
            // A newer keystroke replaced this search.
        } catch let error as URLError where error.code == .cancelled {
            // Same as above, cancelled inside URLSession.
        } catch {
            searchError = error.localizedDescription
        }
    }

    /// Tries a server and token, and saves them only if Vidi answers. Returns an error to show, or nil.
    func connect(server raw: String, token rawToken: String) async -> String? {
        guard let url = Self.serverURL(from: raw) else {
            return "Enter your Vidi address, like https://vidi.example.com."
        }
        if url.scheme == "http" && !Self.isLocal(url) {
            return "Use https:// for a Vidi outside your home network."
        }
        let candidate = VidiAPI(baseURL: url, token: VidiKeychain.normalize(rawToken))
        do {
            let loaded = try await candidate.items()
            api = candidate
            UserDefaults.standard.set(url.absoluteString, forKey: VidiAPI.serverURLKey)
            VidiKeychain.serverURL = url.absoluteString
            VidiKeychain.token = candidate.token
            items = loaded
            error = nil
            return nil
        } catch VidiAPIError.http(401) {
            return candidate.token.isEmpty
                ? "This Vidi uses sign-in, so this \(VidiDevice.name) needs a device token. In Vidi on the web, open Settings → Apple TV and other devices → Create token."
                : "Vidi rejected this token. Create a new one in Vidi on the web: Settings → Apple TV and other devices."
        } catch is DecodingError {
            return "That address answered, but not like Vidi. If it shows a sign-in page, use an address that reaches Vidi directly."
        } catch is URLError {
            return "Couldn’t reach \(url.host ?? raw). Check the address and that this \(VidiDevice.name) can reach it."
        } catch {
            return error.localizedDescription
        }
    }

    /// Forgets the server and token on this device.
    func disconnect() {
        api = VidiAPI(baseURL: nil, token: "")
        UserDefaults.standard.removeObject(forKey: VidiAPI.serverURLKey)
        VidiKeychain.serverURL = ""
        VidiKeychain.token = ""
        items = []
        searchResults = []
        error = nil
    }

    /// Accepts "vidi.example.com", "https://vidi.example.com/" and the like.
    static func serverURL(from raw: String) -> URL? {
        var text = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        while text.hasSuffix("/") { text.removeLast() }
        guard !text.isEmpty else { return nil }
        if !text.contains("://") { text = "https://" + text }
        guard let url = URL(string: text), let host = url.host, !host.isEmpty,
              url.scheme == "https" || url.scheme == "http" else { return nil }
        return url
    }

    /// Plain HTTP is only allowed for a Vidi server on this machine or the local network (development).
    private static func isLocal(_ url: URL) -> Bool {
        guard let host = url.host?.lowercased() else { return false }
        return host == "localhost" || host == "127.0.0.1" || host.hasSuffix(".local") || host.hasPrefix("192.168.") || host.hasPrefix("10.")
    }
}
