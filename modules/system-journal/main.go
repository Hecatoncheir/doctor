package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.journal", "Ошибки системного журнала", "System journal errors")
}
