package main

import "github.com/Hecatoncheir/doctor/internal/systemcheck"

func main() {
	systemcheck.Register("system.zombies", "Процессы-зомби", "Zombie processes")
}
