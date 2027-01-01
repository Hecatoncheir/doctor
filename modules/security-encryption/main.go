package main

import "github.com/Hecatoncheir/doctor/internal/securitycheck"

func main() {
	securitycheck.Register("security.encryption", "Шифрование системных томов", "System volume encryption")
}
