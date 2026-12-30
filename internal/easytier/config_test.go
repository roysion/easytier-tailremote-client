package easytier

import (
	"strings"
	"testing"

	"github.com/roysion/easytier-tailremote-client/internal/license"
)

func TestRenderConfig(t *testing.T) {
	net := &license.NetworkConfig{
		NetworkName:   "my-net",
		NetworkSecret: "s3cret",
		Peers:         []string{"tcp://public.easytier.top:11010"},
		IPv4:          "10.144.144.1/24",
		Hostname:      "office-pc",
		Flags:         map[string]any{"latency_first": true, "mtu": 1400},
	}
	out := RenderConfig(net, "fallback")
	for _, want := range []string{
		`hostname = "office-pc"`,
		`dhcp = false`,
		`ipv4 = "10.144.144.1/24"`,
		`network_name = "my-net"`,
		`network_secret = "s3cret"`,
		`uri = "tcp://public.easytier.top:11010"`,
		`latency_first = true`,
		`mtu = 1400`,
		`no_tun = false`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("config missing %q\n%s", want, out)
		}
	}
}

func TestRenderConfigDHCP(t *testing.T) {
	net := &license.NetworkConfig{NetworkName: "n"}
	out := RenderConfig(net, "host")
	if !strings.Contains(out, "dhcp = true") {
		t.Errorf("expected dhcp = true\n%s", out)
	}
	if strings.Contains(out, "ipv4 =") {
		t.Errorf("unexpected ipv4\n%s", out)
	}
}

func TestTomlQuote(t *testing.T) {
	if got := tomlQuote(`a"b\c`); got != `"a\"b\\c"` {
		t.Fatalf("unexpected quote: %s", got)
	}
}
