package main

import "github.com/Hecatoncheir/doctor/internal/archcheck"

func main() {
	archcheck.Register("arch.ignored", "Исключения из обновления", "Ignored packages and groups")
}
