package main

import "github.com/Hecatoncheir/doctor/internal/netcheck"

func main() {
	netcheck.Register("network.latency", "Задержка и потери", "Latency and packet loss")
}
