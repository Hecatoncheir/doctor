package main

import "testing"

func TestSecurityWASM(t *testing.T) {
	check := factCheck(t)
	for _, key := range []string{"secureboot", "tpm", "firewall", "autoupdates", "encryption", "lsm", "certificates", "backups"} {
		id := "security." + key
		check(id, "", "UNKNOWN")
		check(id, "[]", "SKIP")
	}
	for _, key := range []string{"secureboot", "tpm", "firewall", "autoupdates", "encryption", "lsm"} {
		check("security."+key, `[{"name":"test","state":"active"}]`, "INFO")
	}
	check("security.audit", "", "UNKNOWN")
	check("security.audit", "[]", "PASS")
	check("security.audit", `[{"name":"test","state":"arch-audit"}]`, "WARN")
	check("security.certificates", `[{"name":"X.509","values":{"days":31}}]`, "INFO")
	check("security.certificates", `[{"name":"X.509","values":{"days":30}}]`, "WARN")
	check("security.certificates", `[{"name":"X.509","values":{"days":-1}}]`, "WARN")
	check("security.certificates", `[{"name":"X.509","state":"invalid"}]`, "UNKNOWN")
	check("security.backups", `[{"name":"backup","state":"enabled","values":{"hours":12,"max_age_hours":12}}]`, "PASS")
	check("security.backups", `[{"name":"backup","state":"enabled","values":{"hours":24,"max_age_hours":12}}]`, "WARN")
	check("security.backups", `[{"name":"backup.timer","state":"active"}]`, "UNKNOWN")
}
