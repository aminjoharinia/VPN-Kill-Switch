package daemon

import "testing"

func TestLoopbackProxyServer(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1:10808": "127.0.0.1:10808",
		"localhost:7890":  "localhost:7890",
		"[::1]:1080":      "[::1]:1080",
		"http=127.0.0.1:10809;https=127.0.0.1:10809": "127.0.0.1:10809",
		"socks://127.0.0.1:7890":                     "socks://127.0.0.1:7890",
		"http://127.0.0.1:33331/commands/pac":        "http://127.0.0.1:33331/commands/pac",
		"http://127.0.0.1:33331/pac?t=1&a=b":         "http://127.0.0.1:33331/pac?t=1&a=b",
		"proxy.corp.example:8080":                    "",
		"http=proxy.corp.example:8080":               "",
		"http://wpad.corp.example/wpad.dat":          "",
		"":                                           "",
	}
	for in, want := range cases {
		if got := loopbackProxyServer(in); got != want {
			t.Errorf("loopbackProxyServer(%q) = %q, want %q", in, got, want)
		}
	}
}
