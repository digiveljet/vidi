import SwiftUI
import UIKit

@main
struct VidiApp: App {
    @StateObject private var model = LibraryModel()

    init() {
        // Archivo in the navigation bar titles; the bar stays clear until content scrolls under it.
        let titles: [NSAttributedString.Key: Any] = [.font: VidiFont.uiFont(17, weight: 620, width: 105), .foregroundColor: UIColor(Vidi.ink)]
        let large: [NSAttributedString.Key: Any] = [.font: VidiFont.uiFont(34, weight: 660), .foregroundColor: UIColor(Vidi.ink), .kern: -0.9]
        let scrolled = UINavigationBarAppearance()
        scrolled.configureWithDefaultBackground()
        scrolled.titleTextAttributes = titles
        scrolled.largeTitleTextAttributes = large
        let edge = UINavigationBarAppearance()
        edge.configureWithTransparentBackground()
        edge.titleTextAttributes = titles
        edge.largeTitleTextAttributes = large
        UINavigationBar.appearance().standardAppearance = scrolled
        UINavigationBar.appearance().compactAppearance = scrolled
        UINavigationBar.appearance().scrollEdgeAppearance = edge
    }

    var body: some Scene {
        WindowGroup {
            ContentView()
                // Inside .environmentObject: the refresher reads the model from the environment.
                .keepsLibraryFresh(every: .seconds(60))
                .environmentObject(model)
                .task { await model.load() }
        }
    }
}
