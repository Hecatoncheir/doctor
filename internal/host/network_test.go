package host

import (
	"slices"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestNetworkPolicy(t *testing.T) {
	for _, name := range []string{"network.internet", "network.dns", "network.latency"} {
		if ValidateSource(p.Manifest{}, name) == nil || ValidateSource(p.Manifest{Execution: &p.Execution{}}, name) == nil {
			t.Fatal(name)
		}
		if err := ValidateSource(p.Manifest{Execution: &p.Execution{Network: true}}, name); err != nil {
			t.Fatal(err)
		}
	}
	keys := proxyNames(func(k string) string {
		if k == "http_proxy" {
			return "https://user:secret@example.invalid"
		}
		return ""
	})
	if !slices.Equal(keys, []string{"HTTP_PROXY"}) {
		t.Fatal(keys)
	}
}

func TestRouteFacts(t *testing.T) {
	v := linkState([]facts.Link{{Name: "wg0", Tunnel: true, Up: true, Addresses: []string{"fe80::1/64", "2001:db8::1/64"}}, {Name: "lo"}})
	addRoutes(&v, []routeRow{{Dst: "default", Dev: "wg0"}, {Dst: "default", Dev: "eth0", Flags: []string{"linkdown"}}, {Dst: "default", Type: "blackhole"}}, true)
	if !v.IPv6Address || !v.IPv6 || !v.Online || v.Tunnels["wg0"] != 1 || !slices.Equal(v.Gateways, []string{"IPv6 · wg0"}) {
		t.Fatal(v)
	}
	n := netSample{}
	n.linkOnce.Do(func() { n.links = []facts.Link{} })
	for _, id := range []string{"network.dns", "network.internet", "network.latency"} {
		got, err := n.read(t.Context(), id)
		if err != nil || got.(facts.Probe).State != "offline" {
			t.Fatal(id, got, err)
		}
	}
}

func TestNetworkMeasurements(t *testing.T) {
	radio, err := wireless("Inter-| Quality\nheader\nwlan0: 0 42. -68. -256")
	if err != nil || len(radio) != 1 || radio[0].Signal != -68 {
		t.Fatal(radio, err)
	}
	if _, err = wireless("invalid"); err == nil {
		t.Fatal("неверный сигнал")
	}
	v, err := parsePing("3 packets transmitted, 2 received, 33% packet loss\nrtt min/avg/max/mdev = 5.1/8.2/12.3/1.1 ms")
	if err != nil || v.Milliseconds != 8.2 || v.Received != 2 {
		t.Fatal(v, err)
	}
	if _, err = parsePing("3 packets transmitted, 0 received, 100% packet loss"); err != nil {
		t.Fatal(err)
	}
	if _, err = parsePing("3 packets transmitted, 1 received"); err == nil {
		t.Fatal("нет статистики времени")
	}
}
