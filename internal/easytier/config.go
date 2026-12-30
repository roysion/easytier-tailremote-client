// Package easytier 负责生成 EasyTier 配置并管理 easytier-core 进程。
package easytier

import (
	"fmt"
	"sort"
	"strings"

	"github.com/roysion/easytier-tailremote-client/internal/license"
)

// RenderConfig 根据授权中的网络配置生成 EasyTier TOML 配置。
func RenderConfig(net *license.NetworkConfig, defaultHostname string) string {
	var b strings.Builder
	hostname := net.Hostname
	if hostname == "" {
		hostname = defaultHostname
	}
	b.WriteString("instance_name = \"default\"\n")
	b.WriteString("hostname = " + tomlQuote(hostname) + "\n")
	if net.IPv4 != "" {
		b.WriteString("dhcp = false\n")
		b.WriteString("ipv4 = " + tomlQuote(net.IPv4) + "\n")
	} else {
		b.WriteString("dhcp = true\n")
	}
	rpcPort := net.RPCPort
	if rpcPort == 0 {
		rpcPort = 15888
	}
	b.WriteString(fmt.Sprintf("rpc_portal = \"127.0.0.1:%d\"\n", rpcPort))
	listeners := net.Listeners
	if len(listeners) == 0 {
		listeners = []string{"tcp://0.0.0.0:11010", "udp://0.0.0.0:11010"}
	}
	b.WriteString("listeners = [" + tomlQuoteList(listeners) + "]\n")
	b.WriteString("mapped_listeners = []\n")

	b.WriteString("\n[network_identity]\n")
	b.WriteString("network_name = " + tomlQuote(net.NetworkName) + "\n")
	b.WriteString("network_secret = " + tomlQuote(net.NetworkSecret) + "\n")

	for _, peer := range net.Peers {
		peer = strings.TrimSpace(peer)
		if peer == "" {
			continue
		}
		b.WriteString("\n[[peer]]\n")
		b.WriteString("uri = " + tomlQuote(peer) + "\n")
	}

	flags := map[string]any{
		"enable_encryption": true,
		"enable_ipv6":       true,
		"mtu":               1380,
		"latency_first":     false,
		"no_tun":            false,
	}
	for k, v := range net.Flags {
		if validKey(k) {
			flags[k] = v
		}
	}
	keys := make([]string, 0, len(flags))
	for k := range flags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b.WriteString("\n[flags]\n")
	for _, k := range keys {
		if v, ok := tomlValue(flags[k]); ok {
			b.WriteString(k + " = " + v + "\n")
		}
	}
	return b.String()
}

func validKey(k string) bool {
	if k == "" {
		return false
	}
	for _, r := range k {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

func tomlValue(v any) (string, bool) {
	switch x := v.(type) {
	case bool:
		if x {
			return "true", true
		}
		return "false", true
	case string:
		return tomlQuote(x), true
	case int:
		return fmt.Sprintf("%d", x), true
	case int64:
		return fmt.Sprintf("%d", x), true
	case float64:
		return fmt.Sprintf("%g", x), true
	case []any:
		items := make([]string, 0, len(x))
		for _, item := range x {
			s, ok := tomlValue(item)
			if !ok {
				return "", false
			}
			items = append(items, s)
		}
		return "[" + strings.Join(items, ", ") + "]", true
	default:
		return "", false
	}
}

func tomlQuoteList(list []string) string {
	items := make([]string, 0, len(list))
	for _, s := range list {
		items = append(items, tomlQuote(s))
	}
	return strings.Join(items, ", ")
}

func tomlQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				b.WriteString(fmt.Sprintf(`\u%04X`, r))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
