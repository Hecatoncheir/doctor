package host

import (
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestPerformance(t *testing.T) {
	v, err := cpuTimes("cpu  10 5 5 30 3 2 4 1 4 2\ncpu0 10 5 5 30 3 2 4 1 4 2\nintr 3")
	if err != nil || v["cpu"].Busy != 27 || v["cpu0"].Total != 60 {
		t.Fatal(v, err)
	}
	for _, s := range []string{"cpu", "cpu0 0 0 0 0 0 0 0 0", "cpu 1 x 3 4 5 6 7 8"} {
		if _, err := cpuTimes(s); err == nil {
			t.Fatal(s)
		}
	}
	values := p.Pressure{}
	parsePressure(values, "cpu", "some avg60=2 avg10=1 avg300=3 total=7\nfull avg10=0 avg60=0 avg300=0 total=0")
	parsePressure(values, "io", "some avg10=NaN avg60=1 avg300=1")
	if len(values) != 1 || values["cpu.some"] != [3]float64{1, 2, 3} {
		t.Fatal(values)
	}
}

func TestProcesses(t *testing.T) {
	v, ok := parseProc("23 (a) b) R 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24")
	if !ok || v.name != "a) b" || v.ticks != 29 || v.started != 22 || v.pid != 23 {
		t.Fatal(v, ok)
	}
	a := map[int]procSample{23: v, 24: {pid: 24, name: "x", started: 42}, 25: {pid: 25, started: 1}}
	b := map[int]procSample{23: v, 24: {pid: 24, name: "x", started: 42, ticks: 25}, 25: {pid: 25, started: 2, ticks: 500}}
	got := topProcesses(a, b, 100)
	if len(got.CPU) != 2 || got.CPU[0].PID != 24 || got.CPU[0].CPU != 25 || got.Memory[0].PID != 23 {
		t.Fatal(got)
	}
}
