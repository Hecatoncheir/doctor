package main

import "github.com/Hecatoncheir/doctor/internal/archcheck"

func main() {
	archcheck.Register("arch.dkms", "Модули DKMS", "DKMS modules")
}
