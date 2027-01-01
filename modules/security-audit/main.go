package main

import "github.com/Hecatoncheir/doctor/internal/securitycheck"

func main() {
	securitycheck.Register("security.audit", "Бюллетени безопасности Arch", "Arch security advisories")
}
