import SwiftUI

struct LibraryView: View {
    @EnvironmentObject private var model: LibraryModel
    let openSettings: () -> Void
    @State private var path = LibraryView.initialPath

    /// Debug builds accept `-vidiOpenItem <id>` to open a title page, and `-vidiOpenPerson <name>`
    /// a person page, on launch (for checking layouts).
    private static var initialPath: NavigationPath {
        var path = NavigationPath()
        #if DEBUG
        let id = UserDefaults.standard.integer(forKey: "vidiOpenItem")
        if id > 0 { path.append(id) }
        if let name = UserDefaults.standard.string(forKey: "vidiOpenPerson") { path.append(PersonRoute(name: name)) }
        #endif
        return path
    }

    var body: some View {
        NavigationStack(path: $path) {
            Group {
                if model.isLoading && model.items.isEmpty {
                    ProgressView("Loading Vidi…").font(VidiFont.body)
                } else if let error = model.error, model.items.isEmpty {
                    ContentUnavailableView {
                        Label("Vidi is not connected", systemImage: "film.stack")
                    } description: {
                        Text(error)
                    } actions: {
                        Button("Try again") { Task { await model.load() } }
                        Button("Settings", action: openSettings)
                    }
                } else {
                    library
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Vidi.ground.ignoresSafeArea())
            .navigationDestination(for: Int.self) { DetailView(id: $0) }
            .navigationDestination(for: PersonRoute.self) { PersonView(route: $0) }
        }
        .onChange(of: model.pendingOpenID, initial: true) { _, id in
            guard let id else { return }
            path = NavigationPath([id])
            model.pendingOpenID = nil
        }
    }

    private var library: some View {
        ScrollViewReader { proxy in
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 72) {
                intro
                if !model.watchNext.isEmpty { watchNext }
                titleIndex
                PosterGrid(items: model.filteredItems).id("grid")
            }
            .padding(.horizontal, Vidi.gutter)
            .padding(.vertical, 40)
        }
        #if DEBUG
        // `-vidiScrollTo grid` scrolls to the poster grid once loaded (for checking layouts).
        .task(id: model.items.count) {
            guard UserDefaults.standard.string(forKey: "vidiScrollTo") == "grid", !model.items.isEmpty else { return }
            try? await Task.sleep(for: .seconds(1))
            proxy.scrollTo("grid", anchor: .top)
        }
        #endif
        }
    }

    private var intro: some View {
        HStack(alignment: .bottom) {
            VStack(alignment: .leading, spacing: 18) {
                VidiWordmark()
                Text("Library").font(VidiFont.display).tracking(-2.6).foregroundStyle(Vidi.ink)
                Text("Your private index of films and series.").font(VidiFont.bodyLarge).foregroundStyle(Vidi.muted)
            }
            Spacer()
            Button {
                Task { await model.load() }
            } label: {
                Label(model.isLoading ? "Refreshing…" : "Refresh", systemImage: "arrow.clockwise")
            }
            .buttonStyle(VidiButtonStyle())
            .disabled(model.isLoading)
        }
    }

    /// As on the web: a panel with a grid of compact poster cards, newest first.
    private var watchNext: some View {
        let n = model.watchNext.count
        return VStack(alignment: .leading, spacing: 28) {
            HStack(alignment: .firstTextBaseline, spacing: 24) {
                Text("Watch next").font(VidiFont.section).foregroundStyle(Vidi.ink)
                Spacer(minLength: 0)
                Text("\(n) \(n == 1 ? "title" : "titles")").font(VidiFont.meta).foregroundStyle(Vidi.quiet).monospacedDigit()
            }
            LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 36, alignment: .top), count: 8),
                      alignment: .leading, spacing: 44) {
                ForEach(model.watchNext) { CompactPosterCard(item: $0) }
            }
        }
        .vidiPanel(padding: 36)
        .focusSection()
    }

    private var titleIndex: some View {
        ScrollView(.horizontal) {
            HStack(spacing: 14) {
                ForEach(LibraryFilter.allCases) { f in
                    Button(f.label) { model.filter = f }
                        .buttonStyle(VidiButtonStyle(kind: .pill, isOn: model.filter == f))
                }
            }
            .padding(.vertical, 20)
            .padding(.horizontal, 4)
        }
        .scrollClipDisabled()
        .focusSection()
        .sectionHeading("Title index", detail: summary)
    }

    private var summary: String {
        let n = model.filteredItems.count
        let titles = n == 1 ? "title" : "titles"
        return model.filter == .all ? "\(n) \(titles) in your library" : "\(n) \(titles) · \(model.filter.label)"
    }
}

struct PosterGrid: View {
    let items: [VidiItem]
    private let columns = Array(repeating: GridItem(.flexible(), spacing: 48, alignment: .top), count: 5)

    var body: some View {
        if items.isEmpty {
            ContentUnavailableView("No titles here", systemImage: "rectangle.stack",
                                   description: Text("Try another filter."))
                .frame(maxWidth: .infinity)
                .vidiPanel()
        } else {
            LazyVGrid(columns: columns, alignment: .leading, spacing: 64) {
                ForEach(items) { PosterCard(item: $0) }
            }
        }
    }
}
