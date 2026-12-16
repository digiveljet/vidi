import SwiftUI

enum VidiTab: String, Hashable {
    case library, search, settings
}

struct ContentView: View {
    @EnvironmentObject private var model: LibraryModel
    @State private var selection: VidiTab = ContentView.initialTab

    var body: some View {
        Group {
            if model.isConfigured { tabs } else { OnboardingView() }
        }
        .overlay(alignment: .top) { toast }
        .preferredColorScheme(.dark)
        .tint(Vidi.ink)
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
    }

    /// A short confirmation, dropped from the top like a system banner so it never hides the tab bar.
    @ViewBuilder
    private var toast: some View {
        if let message = model.toast {
            Text(message)
                .font(VidiFont.control)
                .foregroundStyle(Vidi.ink)
                .multilineTextAlignment(.center)
                .padding(.horizontal, 18)
                .padding(.vertical, 12)
                .background(Vidi.panel, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
                .hairline(16)
                // A window above the page: the one place shadows belong.
                .shadow(color: .black.opacity(0.3), radius: 6, y: 2)
                .shadow(color: .black.opacity(0.45), radius: 30, y: 14)
                .padding(.horizontal, 24)
                .padding(.top, 6)
                .transition(.move(edge: .top).combined(with: .opacity))
                .accessibilityAddTraits(.updatesFrequently)
                .allowsHitTesting(false)
                .onAppear { UIAccessibility.post(notification: .announcement, argument: message) }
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
    @State private var query = SearchView.initialQuery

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
                .padding(.top, 8)
                .padding(.bottom, 40)
                .gutter()
            }
            .scrollDismissesKeyboard(.immediately)
            .background(Vidi.ground.ignoresSafeArea())
            .navigationTitle("Search")
            .searchable(text: $query, placement: .navigationBarDrawer(displayMode: .always), prompt: "Titles, genres, people")
            .autocorrectionDisabled()
            .task(id: query) {
                // Debounce typing.
                try? await Task.sleep(for: .milliseconds(300))
                guard !Task.isCancelled else { return }
                await model.search(query)
            }
            .navigationDestination(for: Int.self) { DetailView(id: $0) }
            .navigationDestination(for: PersonRoute.self) { PersonView(route: $0) }
        }
    }

    /// Debug builds accept `-vidiSearch <text>` to start with a query (for checking layouts).
    private static var initialQuery: String {
        #if DEBUG
        return UserDefaults.standard.string(forKey: "vidiSearch") ?? ""
        #else
        return ""
        #endif
    }
}

// MARK: - Connecting

/// First launch: there is no built-in server, so ask for the person's own Vidi.
struct OnboardingView: View {
    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 28) {
                VStack(alignment: .leading, spacing: 14) {
                    VidiWordmark()
                    Text("Connect to your Vidi").font(VidiFont.display).tracking(-1).foregroundStyle(Vidi.ink)
                        .padding(.top, 10)
                    Text("Vidi is your own film and series index. Enter the address of your Vidi server to see your library on this \(VidiDevice.name).")
                        .font(VidiFont.bodyLarge).foregroundStyle(Vidi.muted).lineSpacing(3)
                }

                ConnectForm().vidiPanel()

                VStack(alignment: .leading, spacing: 14) {
                    step("1", "If your Vidi uses sign-in, open it in a browser and go to Settings → Apple TV and other devices.")
                    step("2", "Create a token there, copy it and paste it above.")
                    step("3", "Use an address that reaches Vidi directly, not through the sign-in page.")
                }
            }
            .frame(maxWidth: 560, alignment: .leading)
            .frame(maxWidth: .infinity)
            .padding(.vertical, 32)
            .gutter()
        }
        .scrollDismissesKeyboard(.interactively)
        .background(Vidi.ground.ignoresSafeArea())
    }

    private func step(_ n: String, _ text: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 12) {
            Text(n).font(VidiFont.data(14)).foregroundStyle(Vidi.quiet)
            Text(text).font(VidiFont.label).foregroundStyle(Vidi.muted).fixedSize(horizontal: false, vertical: true)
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
    @FocusState private var focus: Field?

    private enum Field { case server, token }

    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            field("Vidi address", help: nil) {
                TextField("https://vidi.example.com", text: $server)
                    .keyboardType(.URL)
                    .textContentType(.URL)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .submitLabel(.next)
                    .focused($focus, equals: .server)
                    .onSubmit { focus = .token }
                    .vidiField()
            }
            field("Device token", help: "Leave empty if your Vidi has no sign-in.") {
                SecureField("Paste the token from Vidi’s Settings", text: $token)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .submitLabel(.go)
                    .focused($focus, equals: .token)
                    .onSubmit(connect)
                    .vidiField()
            }
            Button(action: connect) {
                HStack(spacing: 8) {
                    if connecting { ProgressView().tint(Vidi.ground) }
                    Text(connecting ? "Connecting…" : "Connect")
                }
            }
            .buttonStyle(VidiButtonStyle(kind: .primary, fill: true))
            .disabled(connecting || server.trimmingCharacters(in: .whitespaces).isEmpty)

            if let message {
                Text(message).font(VidiFont.label).foregroundStyle(Vidi.ink).lineSpacing(3)
                    .padding(14)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Vidi.control, in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                    .hairline(12, color: Vidi.lineStrong)
            }
        }
        .onAppear {
            server = model.api.baseURL?.absoluteString ?? ""
            token = model.api.token
        }
    }

    private func connect() {
        guard !connecting, !server.trimmingCharacters(in: .whitespaces).isEmpty else { return }
        focus = nil
        connecting = true
        message = nil
        Task {
            message = await model.connect(server: server, token: token)
            connecting = false
            if message == nil { onConnected() }
        }
    }

    private func field<Content: View>(_ label: String, help: String?, @ViewBuilder _ content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(label).font(VidiFont.label).foregroundStyle(Vidi.quiet)
            content()
            if let help { Text(help).font(VidiFont.meta).foregroundStyle(Vidi.quiet) }
        }
    }
}

// MARK: - Settings

struct SettingsView: View {
    @EnvironmentObject private var model: LibraryModel
    let onSaved: () -> Void
    @State private var confirmDisconnect = false

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 32) {
                    if let url = model.api.baseURL {
                        VStack(alignment: .leading, spacing: 12) {
                            Text("Connected to \(url.host ?? url.absoluteString)").font(VidiFont.body).foregroundStyle(Vidi.muted)
                            Link(destination: url) {
                                Label("Open Vidi on the web", systemImage: "safari")
                            }
                            .buttonStyle(VidiButtonStyle())
                        }
                    }

                    VStack(alignment: .leading, spacing: 12) {
                        Text("Server and token").font(VidiFont.section).foregroundStyle(Vidi.ink)
                        ConnectForm(onConnected: onSaved).vidiPanel()
                    }

                    VStack(alignment: .leading, spacing: 8) {
                        Button("Disconnect this \(VidiDevice.name)", role: .destructive) { confirmDisconnect = true }
                            .buttonStyle(VidiButtonStyle())
                        Text("Forgets the server and token on this device. Revoke the token in Vidi’s Settings if the device is lost.")
                            .font(VidiFont.meta).foregroundStyle(Vidi.quiet)
                    }

                    if let version = Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String {
                        Text("Vidi \(version)").font(VidiFont.data(12)).foregroundStyle(Vidi.quiet)
                    }
                }
                .frame(maxWidth: 640, alignment: .leading)
                .padding(.top, 8)
                .padding(.bottom, 40)
                .gutter()
            }
            .scrollDismissesKeyboard(.interactively)
            .background(Vidi.ground.ignoresSafeArea())
            .navigationTitle("Settings")
            .confirmationDialog("Disconnect this \(VidiDevice.name) from Vidi?", isPresented: $confirmDisconnect, titleVisibility: .visible) {
                Button("Disconnect", role: .destructive) { model.disconnect() }
                Button("Cancel", role: .cancel) {}
            }
        }
    }
}
