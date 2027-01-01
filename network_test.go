package main

import "testing"

func TestNetworkWASM(t *testing.T) {
	check := factCheck(t)
	for _, id := range []string{"interfaces", "mtu", "dns", "internet", "gateway", "traffic", "wifi", "latency", "vpn", "ipv6", "proxy"} {
		check("network."+id, "", "UNKNOWN")
	}
	const local = `[{"name":"en0","up":true,"mtu":1500,"addresses":["10.0.0.2/24"]}]`
	const route = `{"online":true,"gateways":["en0"],"tunnels":{"wg0":1},"ipv6_address":true,"ipv6":true}`
	check("network.interfaces", local, "PASS")
	check("network.interfaces", "[]", "SKIP")
	check("network.interfaces", `[{"name":"en0","up":true,"mtu":1500,"addresses":[]}]`, "WARN")
	check("network.mtu", local, "PASS")
	check("network.mtu", `[{"name":"en0","up":true,"mtu":1200,"addresses":["2001:db8::1/64"]}]`, "WARN")
	check("network.gateway", route, "PASS")
	check("network.vpn", route, "INFO")
	check("network.ipv6", route, "PASS")
	check("network.gateway", `{"online":true,"gateways":[],"tunnels":{},"ipv6_address":false,"ipv6":false}`, "WARN")
	check("network.proxy", `["HTTP_PROXY"]`, "INFO")
	check("network.wifi", "[]", "SKIP")
	check("network.wifi", `[{"name":"wifi","signal":-80,"quality":30}]`, "WARN")
	check("network.wifi", `[{"name":"wifi","signal":-60,"quality":60}]`, "INFO")
	check("network.traffic", `[{"name":"en0","rx_bytes_sec":1200,"tx_bytes_sec":4000}]`, "INFO")
	check("network.latency", `{"state":"icmp","sent":3,"received":2,"milliseconds":12}`, "WARN")
	check("network.latency", `{"state":"icmp","sent":3,"received":3,"milliseconds":15}`, "PASS")
	check("network.internet", `{"state":"offline"}`, "SKIP")
	check("network.internet", `{"state":"http","code":503}`, "WARN")
	check("network.internet", `{"state":"http","code":200}`, "PASS")
	check("network.dns", `{"state":"ok"}`, "PASS")
	check("network.dns", `{"state":"dns"}`, "WARN")
}
