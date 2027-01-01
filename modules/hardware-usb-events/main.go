package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("hardware.usb.events", "Отключения USB", "USB disconnections")
}
