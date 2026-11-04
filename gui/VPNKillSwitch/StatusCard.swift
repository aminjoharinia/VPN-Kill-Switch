import SwiftUI

/// Hero card, in Daftar's card style: a gradient tint of the state's tone
/// with a border in it, so state is legible from across the room without
/// reading a word.
struct StatusCard: View {
    let power: PowerState
    let protection: Protection
    let status: DaemonStatus?

    // While turning on or off the card follows the toolbar chip, rather
    // than showing the previous state's colour for several seconds.
    private var tint: Color { power.busy ? power.color : protection.color }

    private var title: String {
        switch power {
        case .starting: return "Starting\u{2026}"
        case .stopping: return "Stopping\u{2026}"
        default:
            if protection == .blocked, status?.verifying == true { return "Verifying Tunnel" }
            if protection == .blocked, status?.proxyMode == true { return "TUN Mode Needed" }
            return protection.title
        }
    }

    private var symbol: String {
        power.busy ? "shield.lefthalf.filled" : protection.symbol
    }

    private var subtitle: String {
        switch power {
        case .starting: return "Waiting for the kill switch to report in."
        case .stopping: return "Removing the firewall rules and stopping the daemon."
        default: break
        }
        guard let status else {
            return "The kill switch is not running. Traffic is unprotected."
        }
        switch protection {
        case .blocked where status.reconnectWindow:
            return "Your VPN is connecting to a server. Its tunnel already holds the route, so the link is open for a few seconds while it reaches the server."
        case .blocked where status.reconnectAssist:
            return "Your VPN is reconnecting. DNS is briefly allowed so it can look up its server; all other traffic stays cut."
        case .blocked where status.proxyMode, .armed where status.proxyMode:
            return "Your VPN app is in proxy mode, so there is no tunnel to guard and traffic stays cut. Turn on its TUN mode (also called VPN or Enhanced mode)."
        case .blocked where status.verifying:
            return "Tunnel found. Holding traffic until a test request confirms it works."
        case .blocked:
            return "The tunnel stopped carrying traffic. Everything except your LAN is cut."
        case .armed:
            return status.vpnState == "up"
                ? "Traffic leaves only through the tunnel. No detection delay."
                : "Tunnel is down. Traffic stays cut until it returns."
        case .protected:
            return "Tunnel is carrying traffic. Traffic will be cut the moment it stops."
        case .off:
            return "The kill switch is not running."
        }
    }

    /// The card's one headline figure: how long the tunnel has been up,
    /// or the switch's own state when there is no session to time.
    @ViewBuilder private var headline: some View {
        if !power.busy, let status,
           let started = status.sessionStartedAt, status.vpnState == "up" {
            // Its own clock, ticking on whole seconds counted from the
            // session start. Redrawn only when status.json changed, the
            // value followed the daemon's write timing instead — about once
            // a second but not in step with the clock — so it skipped
            // numbers (21, 23, 24, 27…).
            TimelineView(.periodic(from: started, by: 1)) { context in
                DaftarPill(label: "Connected for",
                           value: Format.duration(context.date.timeIntervalSince(started).rounded()),
                           tone: tint)
            }
        } else if !power.busy, let status, status.blocked {
            // While traffic is cut the headline is how long for, in the
            // card's own colour. A green "Kill switch ON" here read as a
            // contradiction beside an orange "Traffic Blocked".
            let label = status.verifying ? "Holding for" : "Blocked for"
            if let since = status.blockedSince {
                TimelineView(.periodic(from: since, by: 1)) { context in
                    DaftarPill(label: label,
                               value: Format.duration(max(0, context.date.timeIntervalSince(since)).rounded()),
                               tone: tint)
                }
            } else {
                DaftarPill(label: "Traffic", value: "HELD", tone: tint)
            }
        } else if !power.busy {
            DaftarPill(label: "Kill switch", value: power.label, tone: power.color)
        }
    }

    var body: some View {
        HStack(alignment: .center, spacing: 16) {
            DaftarIconTile(symbol: symbol, tone: tint, size: 56, radius: 16)

            VStack(alignment: .leading, spacing: 4) {
                Text(title)
                    .font(.system(size: 24, weight: .bold))
                    .contentTransition(.numericText())

                Text(subtitle)
                    .font(.system(size: 13))
                    .foregroundStyle(.secondary)
                    .fixedSize(horizontal: false, vertical: true)

                // Only worth showing when something is wrong. While
                // protected it just repeats the facts under Tunnel below.
                if let status, protection == .blocked, !power.busy {
                    DaftarBadge(label: status.reason, symbol: "info.circle", tone: tint)
                        .textSelection(.enabled)
                        .padding(.top, 4)
                }
            }
            Spacer(minLength: 12)
            headline
        }
        .padding(20)
        .frame(maxWidth: .infinity, alignment: .leading)
        .daftarCard(tint)
        .animation(.smooth(duration: 0.35), value: protection)
        .animation(.smooth(duration: 0.35), value: power)
    }
}
