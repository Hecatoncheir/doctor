package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.boot.slow", "Долгий запуск служб", "Slow services")
}
