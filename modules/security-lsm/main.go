package main

import "github.com/Hecatoncheir/doctor/internal/securitycheck"

func main() {
	securitycheck.Register("security.lsm", "SELinux и AppArmor", "SELinux and AppArmor")
}
