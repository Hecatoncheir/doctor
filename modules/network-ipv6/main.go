package main

import "github.com/Hecatoncheir/doctor/internal/netcheck"

func main() {
	netcheck.Register("network.ipv6", "Подключение IPv6", "IPv6 connectivity")
}
