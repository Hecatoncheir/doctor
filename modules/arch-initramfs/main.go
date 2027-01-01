package main

import "github.com/Hecatoncheir/doctor/internal/archcheck"

func main() {
	archcheck.Register("arch.initramfs", "Образы initramfs", "Initramfs images")
}
