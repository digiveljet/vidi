import SwiftUI
import WebKit

/// YouTube's embedded player in a web view, so a trailer plays inside Vidi.
struct YouTubePlayer: UIViewRepresentable {
    let key: String

    /// YouTube requires embeds in apps to identify themselves with a Referer of `https://<bundle id>`;
    /// without it the player shows error 152/153.
    private static let origin = "https://\(Bundle.main.bundleIdentifier?.lowercased() ?? "fi.kivivuori.vidi")"

    func makeCoordinator() -> Coordinator { Coordinator() }

    func makeUIView(context: Context) -> WKWebView {
        let config = WKWebViewConfiguration()
        config.allowsInlineMediaPlayback = true
        config.mediaTypesRequiringUserActionForPlayback = []
        let web = WKWebView(frame: .zero, configuration: config)
        web.isOpaque = false
        web.backgroundColor = .black
        web.scrollView.isScrollEnabled = false
        web.navigationDelegate = context.coordinator
        web.uiDelegate = context.coordinator
        load(web)
        return web
    }

    func updateUIView(_ web: WKWebView, context: Context) {
        if context.coordinator.key != key { load(web) }
    }

    static func dismantleUIView(_ web: WKWebView, coordinator: Coordinator) {
        web.stopLoading()
        web.loadHTMLString("", baseURL: nil)
    }

    private func load(_ web: WKWebView) {
        (web.navigationDelegate as? Coordinator)?.key = key
        var parts = URLComponents(string: "https://www.youtube.com/embed/")!
        parts.path += key
        parts.queryItems = [
            .init(name: "autoplay", value: "1"),
            .init(name: "playsinline", value: "1"),
            .init(name: "rel", value: "0"),
            .init(name: "modestbranding", value: "1"),
            .init(name: "origin", value: Self.origin),
        ]
        let src = parts.url?.absoluteString ?? ""
        let html = """
        <!doctype html><html><head><meta name="viewport" content="width=device-width,initial-scale=1">
        <style>html,body{margin:0;height:100%;background:#000}iframe{position:fixed;inset:0;width:100%;height:100%;border:0}</style>
        </head><body><iframe src="\(src)" allow="autoplay; encrypted-media; fullscreen; picture-in-picture"
        referrerpolicy="strict-origin-when-cross-origin" allowfullscreen></iframe></body></html>
        """
        web.loadHTMLString(html, baseURL: URL(string: Self.origin))
    }

    /// Keeps the page on the player: links out of it (the YouTube logo, "Watch on YouTube") open outside Vidi.
    final class Coordinator: NSObject, WKNavigationDelegate, WKUIDelegate {
        var key = ""

        func webView(_ web: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
            let leavesPlayer = action.targetFrame?.isMainFrame != false && action.navigationType == .linkActivated
            if leavesPlayer, let url = action.request.url {
                UIApplication.shared.open(url)
                decisionHandler(.cancel)
            } else {
                decisionHandler(.allow)
            }
        }

        func webView(_ web: WKWebView, createWebViewWith config: WKWebViewConfiguration, for action: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
            if let url = action.request.url { UIApplication.shared.open(url) }
            return nil
        }
    }
}

/// The playing trailer, in the same 16:9 rounded frame as its thumbnail.
struct TrailerFrame: View {
    let key: String

    var body: some View {
        Color.black.aspectRatio(16 / 9, contentMode: .fit)
            .overlay { YouTubePlayer(key: key) }
            .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            .hairline(12)
    }
}
