package main

import "github.com/Hecatoncheir/doctor/internal/archcheck"

func main() {
	archcheck.Register("arch.reboot", "Необходимость перезагрузки", "Reboot indication")
}
