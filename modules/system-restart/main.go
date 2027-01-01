package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.restart", "Устаревшие библиотеки", "Deleted libraries")
}
