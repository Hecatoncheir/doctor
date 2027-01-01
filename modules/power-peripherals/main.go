package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("power.peripherals", "Заряд периферии", "Peripheral batteries")
}
