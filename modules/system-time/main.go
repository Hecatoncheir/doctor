package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.time", "Синхронизация времени", "Clock synchronization")
}
