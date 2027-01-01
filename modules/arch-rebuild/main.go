package main

import "github.com/Hecatoncheir/doctor/internal/archcheck"

func main() {
	archcheck.Register("arch.rebuild", "Кандидаты на пересборку", "Rebuild candidates")
}
