import SwiftUI
import TVServices

@main
struct VidiTVApp: App {
    @StateObject private var model = LibraryModel()

    var body: some Scene {
        WindowGroup {
            ContentView()
                // Inside .environmentObject: the refresher reads the model from the environment.
                .keepsLibraryFresh(every: .seconds(30))
                .environmentObject(model)
                .task { await model.load() }
                // Ask tvOS to refresh the Top Shelf whenever Watch next changes.
                .onChange(of: model.watchNext.map(\.id)) { TVTopShelfContentProvider.topShelfContentDidChange() }
        }
    }
}
