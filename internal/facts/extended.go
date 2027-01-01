// Package facts расширяет факты SDK v0.2.0 необязательными полями протокола v1.
package facts

import p "github.com/Hecatoncheir/doctor/sdk/protocol"

type Temperature struct {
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
