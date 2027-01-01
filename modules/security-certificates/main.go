package main

import "github.com/Hecatoncheir/doctor/internal/securitycheck"

func main() {
	securitycheck.Register("security.certificates", "Срок действия сертификатов", "Certificate expiry")
}
