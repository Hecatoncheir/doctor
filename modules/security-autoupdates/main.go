package main

import "github.com/Hecatoncheir/doctor/internal/securitycheck"

func main() {
	securitycheck.Register("security.autoupdates", "Службы автообновления", "Automatic update services")
}
