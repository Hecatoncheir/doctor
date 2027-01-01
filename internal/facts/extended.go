// Package facts расширяет факты SDK v0.2.0 необязательными полями протокола v1.
package facts

import p "github.com/Hecatoncheir/doctor/sdk/protocol"

type ThermalPoint struct {
	DiskBusy *float64 `json:"disk_busy,omitempty"`
	AgeMS    int64    `json:"age_ms"`
	Celsius  float64  `json:"celsius"`
}

type ThermalSeries struct {
	Previous []ThermalPoint `json:"previous,omitempty"`
	CPUBusy  *float64       `json:"cpu_busy,omitempty"`
	DiskBusy *float64       `json:"disk_busy,omitempty"`
}

type Temperature struct {
	Channel string         `json:"-"`
	Alarm   bool           `json:"alarm,omitempty"`
	Series  *ThermalSeries `json:"series,omitempty"`
	p.Temperature
	Max      *float64 `json:"max,omitempty"`
	Critical *float64 `json:"critical,omitempty"`
}

type Swap struct {
	p.Swap
	RAM      *p.Capacity `json:"ram,omitempty"`
	ZRAMOnly *bool       `json:"zram_only,omitempty"`
}

type DiskUsage struct {
	p.DiskUsage
	Nested []p.DiskItem `json:"nested,omitempty"`
}

type Vulkan struct {
	p.Vulkan
	Error string `json:"error,omitempty"`
}

type NVMe struct {
	p.NVMeHealth
	CacheAge *int64 `json:"udisks_age_seconds,omitempty"`
}
