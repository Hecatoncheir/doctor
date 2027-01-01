package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.coredumps", "Аварийные завершения", "Core dumps")
}
