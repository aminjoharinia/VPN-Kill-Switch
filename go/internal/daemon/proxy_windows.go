package daemon

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

const internetSettings = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// detectProxyMode reads the system proxy from each signed-in user's
// registry hive. The service runs as LocalSystem, whose own HKCU is not
// the user's, so it looks under HKEY_USERS at every loaded hive.
func detectProxyMode() string {
	users, err := registry.OpenKey(registry.USERS, "", registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return ""
	}
	defer users.Close()
	sids, err := users.ReadSubKeyNames(-1)
	if err != nil {
		return ""
	}
	for _, sid := range sids {
		// Real accounts only: S-1-5-21-…, not their _Classes twins.
		if !strings.HasPrefix(sid, "S-1-5-21-") || strings.HasSuffix(sid, "_Classes") {
			continue
		}
		if hint := userProxy(sid); hint != "" {
			return hint
		}
	}
	return ""
}

func userProxy(sid string) string {
	k, err := registry.OpenKey(registry.USERS, sid+`\`+internetSettings, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	if enabled, _, err := k.GetIntegerValue("ProxyEnable"); err == nil && enabled == 1 {
		if server, _, err := k.GetStringValue("ProxyServer"); err == nil {
			if s := loopbackProxyServer(server); s != "" {
				return s
			}
		}
	}
	if pac, _, err := k.GetStringValue("AutoConfigURL"); err == nil {
		if s := loopbackProxyServer(pac); s != "" {
			return s
		}
	}
	return ""
}
