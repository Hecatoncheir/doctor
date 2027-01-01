package main

import (
	"github.com/Hecatoncheir/doctor/internal/mountcheck"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "storage.mounts", Name: "Разделы", Version: "1.1.0", Category: "storage",
		Platforms: []string{"linux"}, Requires: []string{"storage.mounts"}, Profiles: []string{"storage"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 30},
		Execution:    &sdk.Execution{Cost: "light"},
		Translations: sdk.Translations{"en": {"release": "free {0} GiB to reach 10%", "name": "Local filesystems", "missing": "No filesystem counters", "free": "free", "unit": "GiB", "readonly": "read-only", "unavailable": "unavailable"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	return mountcheck.Capacity(in, mountcheck.Space)
}
