package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("power.profile", "Профиль питания", "Power profile")
}
