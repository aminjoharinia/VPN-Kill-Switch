package daemon

import (
	"os"
	"strings"
)

// Proxy cores, by their /proc/<pid>/comm (which the kernel cuts to 15
// characters).
var proxyCores = map[string]string{
	"xray":         "Xray",
	"v2ray":        "V2Ray",
	"sing-box":     "sing-box",
	"mihomo":       "Mihomo",
	"verge-mihomo": "Mihomo",
	"clash":        "Clash",
	"clash-meta":   "Clash Meta",
	"hysteria":     "Hysteria",
	"tuic-client":  "TUIC",
	"nekobox_core": "NekoBox",
	"nekoray_core": "NekoRay",
	"HiddifyCli":   "Hiddify",
	"hiddify-core": "Hiddify",
}

// detectProxyMode looks for a running proxy core. Linux has no single
// system proxy a root daemon can read — GNOME and KDE each keep their own
// per user, and many apps read environment variables instead — so a core
// running while no tunnel exists is the sign of proxy mode.
func detectProxyMode() string {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return ""
	}
	for _, e := range entries {
		name := e.Name()
		if name[0] < '0' || name[0] > '9' {
			continue
		}
		comm, err := os.ReadFile("/proc/" + name + "/comm")
		if err != nil {
			continue
		}
		if label, ok := proxyCores[strings.TrimSpace(string(comm))]; ok {
			return label
		}
	}
	return ""
}
