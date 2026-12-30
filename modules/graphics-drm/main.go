package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

func main() {
	sdk.Register(sdk.Check{
		ID: "graphics.drm", Name: "Ошибки DRM", Version: "1.0.0", Category: "graphics",
		Platforms: []string{"linux"}, Requires: []string{"graphics.events"}, Profiles: []string{"hardware", "gaming"},
		Monitoring:   &sdk.Monitoring{Supported: true, Interval: 300},
		Execution:    &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {"name": "DRM errors", "missing": "Kernel log unavailable", "none": "No errors in the sampled kernel log", "other": "Other DRM events"}},

		Run: check,
	})
}

func check(in sdk.Input) sdk.Result {
	v, err := sdk.Fact[sdk.GraphicsEvents](in, "graphics.events")
	if err != nil || v.XID == nil {
		return sdk.Unknown(in.Text("missing", "Журнал ядра недоступен"))
	}
	r := sdk.Pass(in.Text("none", "В выборке журнала ядра нет ошибок DRM"))
	other := in.Text("other", "Другие события DRM")
	if v.Flip+v.Other > 0 {
		r = sdk.Warn(fmt.Sprintf("DRM × %d", v.Flip+v.Other))
		r.Details = []string{fmt.Sprintf("Flip timeout × %d", v.Flip), fmt.Sprintf("%s × %d", other, v.Other)}
	}
	r.Metrics = []sdk.Metric{{Key: "drm.flip", Label: "Flip timeout", Kind: "gauge", Value: float64(v.Flip)}, {Key: "drm.other", Label: other, Kind: "gauge", Value: float64(v.Other)}}
	return r
}
