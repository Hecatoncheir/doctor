package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.kernel", "Ошибки ядра", "Kernel errors")
}
