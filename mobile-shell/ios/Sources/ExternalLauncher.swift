import UIKit

enum ExternalLauncher {
    // Opens RustDesk iOS via verified rustdesk://<peer_id> deep link (zero password).
    @MainActor
    static func openRustDesk(peerID: String) -> Bool {
        guard !peerID.isEmpty,
              let escaped = peerID.addingPercentEncoding(withAllowedCharacters: .urlPathAllowed),
              let url = URL(string: "rustdesk://\(escaped)") else {
            return false
        }
        UIApplication.shared.open(url)
        return true
    }

    @MainActor
    static func prepareMoonlightHandoff(hostIP: String) {
        UIPasteboard.general.string = hostIP
        if let url = URL(string: "moonlight://"), UIApplication.shared.canOpenURL(url) {
            UIApplication.shared.open(url)
        }
    }
}
