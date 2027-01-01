package main

import "testing"

func TestSystemWASM(t *testing.T) {
	check := factCheck(t)
	test := func(id, good, bad string) {
		check(id, good, "PASS")
		check(id, bad, "WARN")
		check(id, "", "UNKNOWN")
	}
	for _, id := range []string{"system.kernel", "system.journal", "system.watchdog", "system.coredumps"} {
		test(id, "[]", `[{"kind":"err","count":2,"first":"2027-01-01T00:00:01Z","last":"2027-01-01T00:00:02Z"}]`)
	}
	for _, id := range []string{"system.services.user", "system.timers"} {
		test(id, `{"total":2,"failed":[]}`, `{"total":1,"failed":["unit"]}`)
	}
	for _, id := range []string{"system.restart", "system.zombies"} {
		test(id, `{"checked":2,"count":0,"skipped":0}`, `{"checked":2,"count":1,"skipped":0,"pids":[12]}`)
		check(id, `{"checked":2,"count":0,"skipped":1}`, "UNKNOWN")
	}
	test("system.time", "true", "false")
	test("system.limits", `{"files":{"used":1,"max":100},"threads":{"used":5,"max":100}}`, `{"files":{"used":90,"max":100},"threads":{"used":5,"max":100}}`)
	check("system.boot", `{"total_seconds":13,"userspace_seconds":10}`, "INFO")
	check("system.boot", `{"total_seconds":13,"userspace_seconds":15}`, "UNKNOWN")
	check("system.boot", "", "UNKNOWN")
	check("system.boot.slow", `[{"name":"test.service","seconds":3}]`, "INFO")
	check("system.boot.slow", `[{"name":"test.service","seconds":30}]`, "WARN")
	check("system.boot.slow", "", "UNKNOWN")
}

func TestKernelAndProcessWASM(t *testing.T) {
	check := factCheck(t)
	amd := `{"kind":"virt/tdx: unsupported","cpu_vendor":"AuthenticAMD","count":1,"first":"1","last":"1"}`
	other := `{"kind":"virt/tdx","count":1,"first":"1","last":"1"}`
	check("system.kernel", "["+amd+"]", "INFO")
	check("system.kernel", "["+amd+","+other+"]", "WARN")
	check("system.kernel", `[{"kind":"virt/tdx: unsupported","cpu_vendor":"GenuineIntel","count":1,"first":"1","last":"1"}]`, "WARN")
	check("system.kernel", `[{"kind":"virt/tdx: unsupported","count":1,"first":"1","last":"1"}]`, "WARN")
	check("system.restart", `{"checked":3,"skipped":1,"count":1,"pids":[12],"mappings":[{"pid":12,"name":"process","libraries":["a.so","b.so.2"]}]}`, "WARN")
}
