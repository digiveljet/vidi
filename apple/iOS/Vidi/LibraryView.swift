import SwiftUI

struct LibraryView: View {
    @EnvironmentObject private var model: LibraryModel
    @Environment(\.horizontalSizeClass) private var sizeClass
    let openSettings: () -> Void
    @State private var path = LibraryView.initialPath
    @State private var addingTitle = AddTitleView.opensAtLaunch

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
                    ProgressView("Loading Vidi…").font(VidiFont.body).tint(Vidi.muted)
                } else if let error = model.error, model.items.isEmpty {
                    ContentUnavailableView {
                        Label("Vidi is not connected", systemImage: "film.stack")
                    } description: {
                        Text(error)
                    } actions: {
                        Button("Try again") { Task { await model.load() } }.buttonStyle(VidiButtonStyle(kind: .primary))
                        Button("Settings", action: openSettings).buttonStyle(VidiButtonStyle(kind: .quiet))
                    }
                } else {
                    library
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Vidi.ground.ignoresSafeArea())
            .navigationTitle("Library")
            .navigationDestination(for: Int.self) { DetailView(id: $0) }
            .navigationDestination(for: PersonRoute.self) { PersonView(route: $0) }
        }
        .sheet(isPresented: $addingTitle) { AddTitleView().presentationBackground(Vidi.panel) }
    }

    private var library: some View {
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 36) {
                    Text("Your private index of films and series.")
                        .font(VidiFont.body).foregroundStyle(Vidi.muted)
                        .gutter()
                    if !model.watchNext.isEmpty { watchNext }
                    titleIndex
                    PosterGrid(items: model.filteredItems).gutter().id("grid")
                }
                // Room to scroll the last row clear of the add button.
                .padding(.bottom, 96)
            }
            .overlay(alignment: .bottomTrailing) { addButton }
            // An unstructured task: the refresh must not be cancelled when the list
            // re-renders mid-request, which made pull to refresh silently do nothing.
            .refreshable { await Task { await model.load(quietly: true) }.value }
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

    /// The web's mobile Add title button (DESIGN.md "Fab").
    private var addButton: some View {
        Button { addingTitle = true } label: {
            Image(systemName: "plus")
                .font(.system(size: 22, weight: .semibold))
                .foregroundStyle(Vidi.ground)
                .frame(width: 56, height: 56)
                .background(Vidi.ink, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
        }
        .buttonStyle(PressStyle())
        .shadow(color: .black.opacity(0.3), radius: 3, y: 2)
        .shadow(color: .black.opacity(0.35), radius: 15, y: 14)
        .padding(16)
        .accessibilityLabel("Add title")
    }

    /// As on the web: a panel with a grid of compact poster cards, newest first.
    private var watchNext: some View {
        let n = model.watchNext.count
        return VStack(alignment: .leading, spacing: regular ? 14 : 12) {
            HStack(alignment: .firstTextBaseline, spacing: 16) {
                Text("Watch next").font(VidiFont.section).foregroundStyle(Vidi.ink)
                Spacer(minLength: 0)
                Text("\(n) \(n == 1 ? "title" : "titles")").font(VidiFont.meta).foregroundStyle(Vidi.quiet).monospacedDigit()
            }
            LazyVGrid(columns: [GridItem(.adaptive(minimum: regular ? 112 : 96), spacing: regular ? 14 : 10, alignment: .top)],
                      alignment: .leading, spacing: regular ? 20 : 16) {
                ForEach(model.watchNext) { CompactPosterCard(item: $0) }
            }
        }
        .vidiPanel(padding: regular ? 18 : 14)
        .gutter()
    }

    private var titleIndex: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) {
                ForEach(LibraryFilter.allCases) { f in
                    Button(f.label) { withAnimation(.easeOut(duration: 0.2)) { model.filter = f } }
                        .buttonStyle(VidiButtonStyle(kind: .pill, isOn: model.filter == f))
                        .accessibilityAddTraits(model.filter == f ? .isSelected : [])
                }
            }
        }
        .railMargins()
        .sectionHeading("Title index", detail: summary)
    }

    private var regular: Bool { sizeClass == .regular }

    private var summary: String {
        let n = model.filteredItems.count
        let titles = n == 1 ? "title" : "titles"
        return model.filter == .all ? "\(n) \(titles)" : "\(n) \(titles) · \(model.filter.label)"
    }
}

/// Two columns on a phone, four to six on iPad (DESIGN.md poster grids).
struct PosterGrid: View {
    let items: [VidiItem]
    private let columns = [GridItem(.adaptive(minimum: 150, maximum: 220), spacing: 14, alignment: .top)]

    var body: some View {
        if items.isEmpty {
            ContentUnavailableView("No titles here", systemImage: "rectangle.stack",
                                   description: Text("Try another filter."))
                .frame(maxWidth: .infinity)
                .vidiPanel()
        } else {
            LazyVGrid(columns: columns, alignment: .leading, spacing: 28) {
                ForEach(items) { PosterCard(item: $0) }
            }
        }
    }
}
