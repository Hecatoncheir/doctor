package main

import (
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func TestAdvisoryAndHardware(t *testing.T) {
	v := facts.Temperature{Temperature: sdk.Temperature{Chip: "nvme-pci-0100", Label: "Sensor 2", Celsius: 83}}
	test := func(status, part string) {
		t.Helper()
		r := assess(sdk.Input{}, v)
		if r.Status != status || !strings.Contains(r.Message, part) {
			t.Fatal(r)
		}
	}
	test("WARN", "разовый")
	v.Series = &facts.ThermalSeries{DiskBusy: new(10.)}
	test("INFO", "занятость диска 10.0")
	for i := int64(3); i <= 30; i += 3 {
		v.Series.Previous = append(v.Series.Previous, facts.ThermalPoint{AgeMS: i * 1000, Celsius: 81})
	}
	test("WARN", "30 с")
	v.Series.Previous[1].Celsius = 75
	test("INFO", "3 с")
	v.Celsius = 66
	test("INFO", "снова ниже")
	v.Alarm = true
	test("WARN", "аппаратная тревога")
	v.Critical = new(65.)
	test("CRITICAL", "критический")
	v.Alarm = false
	v.Critical = nil
	v.Max = new(65.)
	test("WARN", "порог датчика")
}

func TestDiskTrend(t *testing.T) {
	v := facts.Temperature{Temperature: sdk.Temperature{Chip: "nvme-pci-0100", Label: "Sensor 2", Celsius: 81}}
	s := &facts.ThermalSeries{DiskBusy: new(4.)}
	v.Series = s
	for ms := int64(3000); ms <= 30000; ms += 3000 {
		s.Previous = append(s.Previous, facts.ThermalPoint{AgeMS: ms, Celsius: 84, DiskBusy: new(7.)})
	}
	check := func(want string, quiet bool) {
		t.Helper()
		line := assess(sdk.Input{}, v).Message
		if !strings.Contains(line, want) || strings.Contains(line, "не выше 10%") != quiet {
			t.Fatal(line)
		}
	}
	check("-3.0 °C за 30 с", true)
	s.Previous[1].DiskBusy = new(90.)
	check("после уменьшения нагрузки", false)
	s.Previous[1].DiskBusy = nil
	check("-3.0 °C", false)
	s.Previous[2].AgeMS = 20000
	check("за 6 с", false)
}
