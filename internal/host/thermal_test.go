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

func TestThermalChannels(t *testing.T) {
	var history ThermalHistory
	disk, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	read := func(sec int, busy *uint64) []facts.Temperature {
		sensors := make([]facts.Temperature, 2)
		for i, label := range []string{"Composite", "Sensor 2"} {
			sensors[i].Chip = "nvme-pci-0100"
			sensors[i].Label = label
			sensors[i].Celsius = float64(45 + i*40 + sec)
		}
		history.observe(sensors, start.Add(time.Duration(sec)*time.Second), thermalLoad{disks: map[string]diskLoad{"nvme-pci-0100": {disk, busy}}})
		return sensors
	}
	read(0, new(uint64(0)))
	read(3, new(uint64(2400)))
	v := read(6, nil)
	for i, sensor := range v {
		series := sensor.Series
		if series.DiskBusy != nil || len(series.Previous) != 2 {
			t.Fatal(series)
		}
		p := series.Previous[0]
		if p.Celsius != float64(48+i*40) || p.DiskBusy == nil || *p.DiskBusy != 80 {
			t.Fatal(p)
		}
	}
}
