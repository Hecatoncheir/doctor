package main

import "github.com/Hecatoncheir/doctor/internal/archcheck"

func main() {
	archcheck.Register("arch.integrity", "Пакеты с отсутствующими файлами", "Packages with missing files")
}
