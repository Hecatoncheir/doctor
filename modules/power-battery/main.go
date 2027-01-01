package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("power.battery", "Батареи компьютера", "System batteries")
}
