package main

import "github.com/Hecatoncheir/doctor/internal/securitycheck"

func main() {
	securitycheck.Register("security.secureboot", "Безопасная загрузка", "Secure Boot")
}
