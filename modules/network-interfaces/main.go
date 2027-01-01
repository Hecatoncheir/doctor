package main

import "github.com/Hecatoncheir/doctor/internal/netcheck"

func main() {
	netcheck.Register("network.interfaces", "Сетевые интерфейсы", "Network interfaces")
}
