package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.timers", "Таймеры systemd", "Systemd timers")
}
