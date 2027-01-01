package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("hardware.board", "Системная плата и BIOS", "Mainboard and BIOS")
}
