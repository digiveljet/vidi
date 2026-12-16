import SwiftUI

enum VidiTab: String, Hashable {
    case library, search, settings
}

struct ContentView: View {
    @EnvironmentObject private var model: LibraryModel
    @State private var selection: VidiTab = ContentView.initialTab

    var body: some View {
        if model.isConfigured { tabs } else { OnboardingView() }
    }

    private var tabs: some View {
        TabView(selection: $selection) {
            LibraryView(openSettings: { selection = .settings })
                .tabItem { Label("Library", systemImage: "film.stack") }
                .tag(VidiTab.library)
            SearchView()
                .tabItem { Label("Search", systemImage: "magnifyingglass") }
                .tag(VidiTab.search)
            SettingsView(onSaved: { selection = .library })
                .tabItem { Label("Settings", systemImage: "gearshape") }
                .tag(VidiTab.settings)
        }
        .background(Vidi.ground.ignoresSafeArea())
        // Top Shelf posters open their title in the library.
        .onOpenURL { url in if model.open(url) { selection = .library } }
        .overlay(alignment: .bottom) { toast }
        .preferredColorScheme(.dark)
        .tint(Vidi.ink)
    }

    @ViewBuilder
    private var toast: some View {
        if let message = model.toast {
            Text(message)
                .font(VidiFont.control)
                .foregroundStyle(Vidi.ink)
                .padding(.horizontal, 36)
                .padding(.vertical, 22)
                .background(Vidi.panel, in: RoundedRectangle(cornerRadius: 20, style: .continuous))
                .hairline(20)
                // A window above the page: the one place shadows belong.
                .shadow(color: .black.opacity(0.3), radius: 6, y: 2)
                .shadow(color: .black.opacity(0.45), radius: 60, y: 30)
                .padding(.bottom, 60)
                .transition(.move(edge: .bottom).combined(with: .opacity))
                .animation(.easeOut(duration: 0.25), value: model.toast)
                .allowsHitTesting(false)
        }
    }

    /// Debug builds accept `-vidiInitialTab search|settings` so each tab can be checked from the command line.
    private static var initialTab: VidiTab {
        #if DEBUG
        if let raw = UserDefaults.standard.string(forKey: "vidiInitialTab"), let tab = VidiTab(rawValue: raw) {
            return tab
        }
        #endif
        return .library
    }
}

// MARK: - Search

struct SearchView: View {
    @EnvironmentObject private var model: LibraryModel
    @State private var query = ""

    var body: some View {
        NavigationStack {
            ScrollView {
                Group {
                    if let error = model.searchError {
                        ContentUnavailableView("Search failed", systemImage: "exclamationmark.triangle", description: Text(error))
                    } else if query.trimmingCharacters(in: .whitespaces).isEmpty {
                        ContentUnavailableView("Search your library", systemImage: "magnifyingglass",
                                               description: Text("Titles, genres, directors and actors."))
                    } else if model.searchResults.isEmpty && !model.isSearching {
                        ContentUnavailableView.search(text: query)
                    } else {
                        PosterGrid(items: model.searchResults)
                    }
                }
                .padding(.horizontal, Vidi.gutter)
                .padding(.vertical, 40)
            }
            .background(Vidi.ground.ignoresSafeArea())
            .searchable(text: $query, prompt: "Titles, genres, people")
            .task(id: query) {
                // Debounce typing on the on-screen keyboard.
                try? await Task.sleep(for: .milliseconds(300))
                guard !Task.isCancelled else { return }
                await model.search(query)
            }
            .navigationDestination(for: Int.self) { DetailView(id: $0) }
            .navigationDestination(for: PersonRoute.self) { PersonView(route: $0) }
        }
    }
}

// MARK: - Connecting

/// First launch: there is no built-in server, so ask for the person's own Vidi.
struct OnboardingView: View {
    var body: some View {
        HStack(alignment: .top, spacing: 120) {
            VStack(alignment: .leading, spacing: 30) {
                VidiWordmark()
                Text("Connect to your Vidi").font(VidiFont.display).tracking(-2.6).foregroundStyle(Vidi.ink)
                Text("Vidi is your own film and series index. Enter the address of your Vidi server to see your library on this Apple TV.")
                    .font(VidiFont.bodyLarge).foregroundStyle(Vidi.muted).lineSpacing(8)
                VStack(alignment: .leading, spacing: 14) {
                    step("1", "If your Vidi uses sign-in, open it in a browser and go to Settings → Apple TV and other devices.")
                    step("2", "Create a token there and paste it here, for example with your iPhone’s keyboard.")
                    step("3", "Use an address that reaches Vidi directly, not through the sign-in page.")
                }
                .padding(.top, 10)
            }
            .frame(maxWidth: 820, alignment: .leading)

            ConnectForm()
                .frame(maxWidth: 760)
                .vidiPanel(padding: 48)
        }
        .padding(.horizontal, Vidi.gutter + 40)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Vidi.ground.ignoresSafeArea())
    }

    private func step(_ n: String, _ text: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 18) {
            Text(n).font(VidiFont.data(24)).foregroundStyle(Vidi.quiet)
            Text(text).font(VidiFont.body).foregroundStyle(Vidi.muted)
        }
    }
}

/// Server address and device token. Saves only after Vidi answers.
struct ConnectForm: View {
    @EnvironmentObject private var model: LibraryModel
    var onConnected: () -> Void = {}
    @State private var server = ""
    @State private var token = ""
    @State private var connecting = false
    @State private var message: String?

    var body: some View {
        VStack(alignment: .leading, spacing: 30) {
            field("Vidi address", help: nil) {
                TextField("https://vidi.example.com", text: $server)
                    .keyboardType(.URL)
                    .textContentType(.URL)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
            }
            field("Device token", help: "Leave empty if your Vidi has no sign-in.") {
                SecureField("Paste the token from Vidi’s Settings", text: $token)
            }
            Button {
                connecting = true
                message = nil
                Task {
                    message = await model.connect(server: server, token: token)
                    connecting = false
                    if message == nil { onConnected() }
                }
            } label: {
                Label(connecting ? "Connecting…" : "Connect", systemImage: "arrow.right")
            }
            .buttonStyle(VidiButtonStyle(kind: .primary))
            .disabled(connecting || server.trimmingCharacters(in: .whitespaces).isEmpty)

            if let message {
                Text(message).font(VidiFont.body).foregroundStyle(Vidi.ink).lineSpacing(6)
                    .padding(22)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Vidi.control, in: RoundedRectangle(cornerRadius: 14, style: .continuous))
                    .hairline(14, color: Vidi.lineStrong)
            }
        }
        .onAppear {
            server = model.api.baseURL?.absoluteString ?? ""
            token = model.api.token
        }
    }

    private func field<Content: View>(_ label: String, help: String?, @ViewBuilder _ content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(label).font(VidiFont.label).foregroundStyle(Vidi.quiet)
            content().font(VidiFont.body)
            if let help { Text(help).font(VidiFont.label).foregroundStyle(Vidi.quiet) }
        }
    }
}

// MARK: - Settings

struct SettingsView: View {
    @EnvironmentObject private var model: LibraryModel
    let onSaved: () -> Void
    @State private var confirmDisconnect = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 40) {
                VStack(alignment: .leading, spacing: 14) {
                    Text("Settings").font(VidiFont.display).tracking(-2.6).foregroundStyle(Vidi.ink)
                    if let host = model.api.baseURL?.host {
                        Text("Connected to \(host)").font(VidiFont.bodyLarge).foregroundStyle(Vidi.muted)
                    }
                }
                ConnectForm(onConnected: onSaved)
                    .frame(maxWidth: 900, alignment: .leading)
                    .vidiPanel(padding: 48)
                VStack(alignment: .leading, spacing: 14) {
                    Button("Disconnect this Apple TV") { confirmDisconnect = true }
                        .buttonStyle(VidiButtonStyle(kind: .quiet))
                    Text("Forgets the server and token on this device. Revoke the token in Vidi’s Settings if the device is lost.")
                        .font(VidiFont.label).foregroundStyle(Vidi.quiet)
                }
            }
            .padding(.horizontal, Vidi.gutter)
            .padding(.vertical, 40)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .background(Vidi.ground.ignoresSafeArea())
        .confirmationDialog("Disconnect this Apple TV from Vidi?", isPresented: $confirmDisconnect) {
            Button("Disconnect", role: .destructive) { model.disconnect() }
            Button("Cancel", role: .cancel) {}
        }
    }
}
