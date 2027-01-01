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
