package facts

type Link struct {
 Name string `json:"name"`
 Up bool `json:"up"`
 MTU int `json:"mtu"`
 Addresses []string `json:"addresses"`
 Tunnel bool `json:"tunnel,omitempty"`
}

type Routes struct {
 Online bool `json:"online"`
 Gateways []string `json:"gateways"`
 IPv6 bool `json:"ipv6"`
 IPv6Address bool `json:"ipv6_address"`
 Tunnels map[string]int `json:"tunnels"`
}

type Probe struct {
 State string `json:"state"`
 Code int `json:"code,omitempty"`
 Sent int `json:"sent,omitempty"`
 Received int `json:"received,omitempty"`
 Milliseconds float64 `json:"milliseconds,omitempty"`
}

type Traffic struct {
 Name string `json:"name"`
 Rx float64 `json:"rx_bytes_sec"`
 Tx float64 `json:"tx_bytes_sec"`
}

type Wireless struct {
 Name string `json:"name"`
 Quality float64 `json:"quality"`
 Signal float64 `json:"signal"`
}
