import Foundation
import TVServices

/// The Vidi row on the Apple TV home screen: Watch next posters, newest first.
/// Selecting a poster opens its title in Vidi (`vidi://title/<id>`). With nothing to show
/// (not connected yet, empty Watch next, server unreachable) it returns nil and tvOS shows
/// the static Top Shelf image from the app's asset catalog.
final class ContentProvider: TVTopShelfContentProvider {
    override func loadTopShelfContent(completionHandler: @escaping (TVTopShelfContent?) -> Void) {
        Task { completionHandler(await Self.watchNextContent()) }
    }

    private struct Title: Decodable {
        let id: Int
        let title: String
        let poster: String?
    }

    private static func watchNextContent() async -> TVTopShelfContent? {
        guard let base = URL(string: VidiKeychain.serverURL),
              var components = URLComponents(url: base.appendingPathComponent("api/items"), resolvingAgainstBaseURL: false)
        else { return nil }
        components.queryItems = [
            URLQueryItem(name: "watch_next", value: "1"),
            URLQueryItem(name: "sort", value: "date_added"),
            URLQueryItem(name: "order", value: "desc"),
        ]
        guard let url = components.url else { return nil }
        var request = URLRequest(url: url, timeoutInterval: 15)
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        let token = VidiKeychain.token
        if !token.isEmpty { request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization") }

        guard let (data, response) = try? await URLSession.shared.data(for: request),
              (response as? HTTPURLResponse)?.statusCode == 200,
              let titles = try? JSONDecoder().decode([Title].self, from: data),
              !titles.isEmpty
        else { return nil }

        let items: [TVTopShelfSectionedItem] = titles.prefix(20).map { t in
            let item = TVTopShelfSectionedItem(identifier: String(t.id))
            item.title = t.title
            item.imageShape = .poster
            if let poster = posterURL(t.poster, server: base) {
                item.setImageURL(poster, for: .screenScale1x)
                item.setImageURL(poster, for: .screenScale2x)
            }
            if let open = URL(string: "vidi://title/\(t.id)") {
                item.displayAction = TVTopShelfAction(url: open)
                item.playAction = TVTopShelfAction(url: open)
            }
            return item
        }
        let section = TVTopShelfItemCollection(items: items)
        section.title = "Watch next"
        return TVTopShelfSectionedContent(sections: [section])
    }

    /// tvOS downloads Top Shelf images itself, without Vidi's token, so only public poster
    /// URLs (IMDb/Amazon, TMDB) are used, asked for at TV resolution. Posters uploaded to
    /// Vidi need sign-in and are left out; those titles show their name only.
    private static func posterURL(_ raw: String?, server: URL) -> URL? {
        guard let raw, var url = URL(string: raw), url.scheme == "https", let host = url.host?.lowercased(),
              host != server.host?.lowercased() else { return nil }
        if host.hasSuffix("media-amazon.com"), let range = raw.range(of: "._V1_") {
            url = URL(string: String(raw[..<range.lowerBound]) + "._V1_SX900.jpg") ?? url
        } else if host == "image.tmdb.org" {
            url = URL(string: raw.replacingOccurrences(of: #"/t/p/w\d+/"#, with: "/t/p/w780/", options: .regularExpression)) ?? url
        }
        return url
    }
}
