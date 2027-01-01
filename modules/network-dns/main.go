package main

import "github.com/Hecatoncheir/doctor/internal/netcheck"

func main() {
	netcheck.Register("network.dns", "Проверка DNS", "DNS resolution")
}
