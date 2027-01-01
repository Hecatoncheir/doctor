package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("hardware.dualsense", "Ошибки DualSense и Bluetooth", "DualSense and Bluetooth errors")
}
