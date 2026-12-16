import Foundation
import Security
import os

enum VidiKeychain {
    /// Accepts a pasted token with surrounding whitespace, quotes or a "Bearer " prefix.
    static func normalize(_ raw: String) -> String {
        var t = raw.trimmingCharacters(in: .whitespacesAndNewlines.union(CharacterSet(charactersIn: "\"'")))
        if t.lowercased().hasPrefix("bearer ") { t = String(t.dropFirst(7)).trimmingCharacters(in: .whitespaces) }
        return t
    }

    /// Fixed to the apps' bundle ID (both apps are "fi.kivivuori.vidi") so the tvOS Top Shelf
    /// extension, whose bundle ID differs, finds the same items. The extension reads them through
    /// the shared keychain access group "<team>.fi.kivivuori.vidi" (see the .entitlements files),
    /// which is also the app's default group, so items stored by older builds are found too.
    /// Keychain items stay on each device.
    private static let service = "fi.kivivuori.vidi"

    /// The device token for the Vidi server.
    static var token: String {
        get { read("machine-token") }
        set { write("machine-token", newValue) }
    }

    /// The Vidi server address, mirrored from the app's settings for the Top Shelf extension.
    static var serverURL: String {
        get { read("server-url") }
        set { write("server-url", newValue) }
    }

    private static func read(_ account: String) -> String {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitOne,
        ]
        var result: CFTypeRef?
        guard SecItemCopyMatching(query as CFDictionary, &result) == errSecSuccess,
              let data = result as? Data else { return "" }
        return String(data: data, encoding: .utf8) ?? ""
    }

    private static func write(_ account: String, _ value: String) {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
        SecItemDelete(query as CFDictionary)
        guard !value.isEmpty else { return }
        var item = query
        item[kSecValueData as String] = Data(value.utf8)
        let status = SecItemAdd(item as CFDictionary, nil)
        if status != errSecSuccess {
            // -34018 means the build has no application-identifier entitlement (e.g. built unsigned).
            Logger(subsystem: service, category: "keychain").error("Could not store \(account, privacy: .public): OSStatus \(status, privacy: .public)")
        }
    }
}
