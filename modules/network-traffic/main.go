package main

import "github.com/Hecatoncheir/doctor/internal/netcheck"

func main() {
	netcheck.Register("network.traffic", "Скорость передачи данных", "Network throughput")
}
