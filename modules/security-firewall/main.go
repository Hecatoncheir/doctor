package main

import "github.com/Hecatoncheir/doctor/internal/securitycheck"

func main() {
	securitycheck.Register("security.firewall", "Службы межсетевого экрана", "Firewall services")
}
