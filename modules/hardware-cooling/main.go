package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("hardware.cooling", "Устройства охлаждения", "Cooling devices")
}
