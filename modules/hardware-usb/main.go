package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("hardware.usb", "Устройства USB", "USB devices")
}
