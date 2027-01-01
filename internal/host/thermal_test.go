package host

import (
	"os"
	"testing"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

func TestThermalContinuity(t *testing.T) {
	var h ThermalHistory
	base := time.Now()
	disk, _ := os.Stat(t.TempDir())
	read := func(sec int) *facts.ThermalSeries {
		v, err := parseSensors([]byte(`{"nvme-pci-0100":{"Sensor 2":{"temp3_input":82,"temp3_alarm":1}}}`), nil)
		if err != nil || !v[0].Alarm {
			t.Fatal(err, v)
		}
		h.observe(v, base.Add(time.Duration(sec)*time.Second), thermalLoad{disks: map[string]diskLoad{"nvme-pci-0100": {disk, new(uint64(sec * 200))}}})
		return v[0].Series
	}
	read(0)
	if s := read(3); len(s.Previous) != 1 || *s.DiskBusy != 20 {
		t.Fatal(s)
	}
	disk, _ = os.Stat(t.TempDir())
	if s := read(6); len(s.Previous) != 0 || s.DiskBusy != nil {
		t.Fatal(s)
	}
	if s := read(16); len(s.Previous) != 0 {
		t.Fatal(s)
	}
	h.observe(nil, base.Add(18*time.Second), thermalLoad{})
	if s := read(19); len(s.Previous) != 0 {
		t.Fatal(s)
	}
	for i := 20; i < 90; i++ {
		if v := read(i); len(v.Previous) > 16 {
			t.Fatal(v)
		}
	}
	disk = nil
	if s := read(90); s != nil {
		t.Fatal(s)
	}
}
