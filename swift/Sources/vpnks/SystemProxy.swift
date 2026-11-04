import Foundation
import SystemConfiguration

/// Whether the system proxy points at this Mac: the sign of a VPN app in
/// proxy mode (v2rayN, Clash, Happ… with TUN off). In that mode there is
/// no tunnel interface, so the kill switch can only block — and without
/// saying so, the block reads as a broken VPN rather than "switch your VPN
/// app to TUN mode".
///
/// Read from configd's dynamic store, which holds the proxies in force for
/// the current network service. One IPC round trip, no process spawned,
/// so it is cheap enough to check on every evaluation with no tunnel.
enum SystemProxy {
    /// "127.0.0.1:10808" for the first loopback proxy in force, or nil.
    static func loopbackProxy() -> String? {
        guard let proxies = SCDynamicStoreCopyProxies(nil) as? [String: Any] else { return nil }

        let kinds: [(enable: CFString, host: CFString, port: CFString)] = [
            (kSCPropNetProxiesSOCKSEnable, kSCPropNetProxiesSOCKSProxy, kSCPropNetProxiesSOCKSPort),
            (kSCPropNetProxiesHTTPSEnable, kSCPropNetProxiesHTTPSProxy, kSCPropNetProxiesHTTPSPort),
            (kSCPropNetProxiesHTTPEnable, kSCPropNetProxiesHTTPProxy, kSCPropNetProxiesHTTPPort),
        ]
        for kind in kinds {
            guard (proxies[kind.enable as String] as? Int) == 1,
                  let host = proxies[kind.host as String] as? String,
                  isLoopback(host) else { continue }
            if let port = proxies[kind.port as String] as? Int { return "\(host):\(port)" }
            return host
        }

        // Clash and others can publish a PAC file from a local server instead.
        if (proxies[kSCPropNetProxiesProxyAutoConfigEnable as String] as? Int) == 1,
           let pac = proxies[kSCPropNetProxiesProxyAutoConfigURLString as String] as? String,
           let host = URL(string: pac)?.host, isLoopback(host) {
            return pac
        }
        return nil
    }

    static func isLoopback(_ host: String) -> Bool {
        let h = host.lowercased().trimmingCharacters(in: CharacterSet(charactersIn: "[]"))
        return h == "localhost" || h == "::1" || h.hasPrefix("127.")
    }
}
