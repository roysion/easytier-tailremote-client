package easytier

import "testing"

func TestParseObjectWrapped(t *testing.T) {
	data := []byte(`{"node_info":{"hostname":"pc1","ipv4_addr":"10.0.0.2/24","version":"2.7.2"}}`)
	obj := parseObject(data)
	if obj == nil {
		t.Fatal("parseObject returned nil")
	}
	if got := getString(obj, "hostname"); got != "pc1" {
		t.Fatalf("hostname = %q", got)
	}
	if got := getString(obj, "ipv4_addr"); got != "10.0.0.2/24" {
		t.Fatalf("ipv4_addr = %q", got)
	}
}

func TestParseObjectArray(t *testing.T) {
	data := []byte(`[{"hostname":"pc2","ipv4_addr":"10.0.0.3/24"}]`)
	obj := parseObject(data)
	if obj == nil || getString(obj, "hostname") != "pc2" {
		t.Fatalf("unexpected object: %v", obj)
	}
}

func TestParsePeers(t *testing.T) {
	data := []byte(`[{"hostname":"a","ipv4":"10.0.0.3","cost":"1","tunnel_proto":"udp"},{"hostname":"b","ipv4_addr":"10.0.0.4"}]`)
	peers := parsePeers(data)
	if len(peers) != 2 {
		t.Fatalf("len = %d", len(peers))
	}
	if peers[0].Hostname != "a" || peers[0].IP != "10.0.0.3" || peers[0].Tunnel != "udp" {
		t.Fatalf("peer0 = %+v", peers[0])
	}
	if peers[1].IP != "10.0.0.4" {
		t.Fatalf("peer1 = %+v", peers[1])
	}
}

func TestStripCIDR(t *testing.T) {
	if got := StripCIDR("10.0.0.2/24"); got != "10.0.0.2" {
		t.Fatalf("got %q", got)
	}
	if got := StripCIDR("10.0.0.2"); got != "10.0.0.2" {
		t.Fatalf("got %q", got)
	}
}
