package main

import "github.com/Hecatoncheir/doctor/internal/netcheck"

func main() {
	netcheck.Register("network.vpn", "Маршруты VPN", "VPN routes")
}
