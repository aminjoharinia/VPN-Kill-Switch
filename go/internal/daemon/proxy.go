package daemon

import (
	"net/url"
	"strings"
	"time"
)

// A VPN app in proxy mode (v2rayN, Clash, Hiddify… with TUN off) creates
// no tunnel, so the kill switch can only block. Without saying why, that
// block reads as a broken VPN instead of "turn on TUN mode". The check
// differs per system (proxy_linux.go, proxy_windows.go) and is cached:
// it runs only while there is no tunnel, but that is every evaluation.
const proxyCheckInterval = 5 * time.Second

func (k *KillSwitch) proxyModeHint() string {
	if time.Since(k.lastProxyCheck) >= proxyCheckInterval {
		k.lastProxyCheck = time.Now()
		k.lastProxyHint = detectProxyMode()
	}
	return k.lastProxyHint
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	return h == "localhost" || h == "::1" || strings.HasPrefix(h, "127.")
}

// loopbackProxyServer picks the first loopback entry out of a proxy
// setting: "127.0.0.1:10808", "http=127.0.0.1:10809;https=…",
// "socks://127.0.0.1:7890", or a PAC URL served from this machine.
func loopbackProxyServer(setting string) string {
	for _, part := range strings.FieldsFunc(setting, func(r rune) bool { return r == ';' || r == ' ' }) {
		if i := strings.IndexByte(part, '='); i >= 0 && !strings.Contains(part[:i], "/") {
			part = part[i+1:]
		}
		addr := part
		if strings.Contains(addr, "://") {
			u, err := url.Parse(addr)
			if err != nil {
				continue
			}
			if isLoopbackHost(u.Hostname()) {
				return part
			}
			continue
		}
		host := addr
		if i := strings.LastIndexByte(addr, ':'); i >= 0 && !strings.HasSuffix(addr, "]") {
			host = addr[:i]
		}
		if isLoopbackHost(host) {
			return part
		}
	}
	return ""
}
