package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("hardware.firmware", "Прошивки fwupd", "Firmware versions")
}
