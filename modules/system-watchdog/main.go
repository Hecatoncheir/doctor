package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.watchdog", "Зависания ядра", "Kernel lockups")
}
