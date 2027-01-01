package host

import (
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"strings"
	"testing"
)

func TestMacSources(t *testing.T) {
	m, err := macMemory("1073741824\n", "Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free: 12.\nPages inactive: 4.\nPages speculative: 3.\n")
	if err != nil || m.Available != 19*16384 {
		t.Fatal(m, err)
	}
	if _, err = macMemory("123", ""); err == nil {
		t.Fatal("неизвестный формат")
	}
	failed, err := launchFailures("PID\tStatus\tLabel\n-\t0\ta\n-\t1\tb\n4\t1\tc\n-\t-9\td\n")
	if err != nil || len(failed) != 1 || failed[0] != "b" {
		t.Fatal(failed, err)
	}
	out, err := macLog(strings.NewReader(`{"timestamp":"2026-07-14 08:02:01.123456+0200","messageType":"Error","eventMessage":"private"}
{"timestamp":"2026-07-14 08:01:01.123456+0200","messageType":"Error"}
{"finished":true}`))
	if err != nil || len(out) != 1 || out[0].Count != 2 || out[0].First != "2026-07-14T06:01:01Z" {
		t.Fatal(out, err)
	}
}

func TestEmptyLaunchd(t *testing.T) {
	failed, err := launchFailures("PID\tStatus\tLabel\n-\t0\tservice\n")
	if err != nil || failed == nil || len(failed) > 0 {
		t.Fatal("при отсутствии ошибок нужно передавать массив", err)
	}
}

func TestWorkstationPermissions(t *testing.T) {
	for _, key := range []string{"ai.duplicates", "ai.models", "dev.caches", "gaming.shaders", "ai.ollama"} {
		if ValidateSource(p.Manifest{ID: "test.bad"}, key) == nil {
			t.Fatal(key)
		}
		if err := ValidateSource(p.Manifest{ID: "test.good", Execution: &p.Execution{Cost: "heavy", Network: true}}, key); err != nil {
			t.Fatal(err)
		}
	}
}
