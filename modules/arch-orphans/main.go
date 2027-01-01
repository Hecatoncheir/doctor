package main

import "github.com/Hecatoncheir/doctor/internal/archcheck"

func main() {
	archcheck.Register("arch.orphans", "Неиспользуемые зависимости", "Orphaned dependencies")
}
