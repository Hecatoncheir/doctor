package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
)

func TestGraphicsWASM(t *testing.T) {
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	if len(a.Errors) > 0 {
		t.Fatal(a.Errors)
	}
	input, result := schema(t, "input"), schema(t, "result")
	run := func(id, facts, status, fragment string) {
		t.Helper()
		in := sdk.Input{OS: "linux", Arch: "amd64", Distro: "arch"}
		if err := json.Unmarshal([]byte(facts), &in.Facts); err != nil {
			t.Fatal(err)
		}
		validateJSON(t, input, in)
		for _, entry := range a.Entries {
			if entry.ID != id {
				continue
			}
			r := a.Engine.Check(t.Context(), entry.Module, in)
			validateJSON(t, result, r)
			if r.Status != status || !strings.Contains(r.Message+" "+strings.Join(r.Details, " "), fragment) {
				t.Fatalf("%s: %+v", id, r)
			}
			return
		}
		t.Fatal(id)
	}
	gpu := `{"gpu.devices":[{"pci":"01","vendor":"NVIDIA","model":"RTX","driver":"nvidia","kernel":"555.1","nvml":"555.1"}]}`
	run("gpu.devices", gpu, "INFO", "NVIDIA RTX")
	run("gpu.driver", gpu, "INFO", "555.1")
	run("gpu.driver", strings.Replace(gpu, "555.1", "554.1", 1), "WARN", "не совпадают")
	telemetry := `{"gpu.telemetry":[{"pci":"01","used":1048576,"total":2097152,"temperature":85,"slowdown":85,"power":135,"limit":180,"usage":0,"reasons":["sw_power_cap"]}],"gpu.processes":[{"pci":"01","pid":77,"bytes":1048576}]}`
	run("gpu.usage", telemetry, "INFO", "0 %")
	run("gpu.memory", telemetry, "INFO", "PID 77")
	run("gpu.power", telemetry, "INFO", "135.0 / 180.0")
	run("gpu.temperature", telemetry, "WARN", "85.0")
	run("gpu.throttling", telemetry, "INFO", "лимит")
	run("gpu.throttling", strings.Replace(telemetry, "sw_power_cap", "hw_thermal_slowdown", 1), "WARN", "температуре")
	run("gpu.throttling", `{"gpu.telemetry":[{"pci":"01","reasons":null}]}`, "UNKNOWN", "")
	run("gpu.throttling", `{"gpu.telemetry":[{"pci":"01","reasons":[]}]}`, "INFO", "Нет активных")
	run("gpu.usage", `{"gpu.telemetry":[{"pci":"01","reasons":null},{"pci":"02","usage":45,"reasons":null}]}`, "INFO", "02 · 45 %")
	events := `{"graphics.events":{"xid":{"31":2},"flip":2,"other":0}}`
	run("gpu.nvidia.errors", events, "WARN", "Xid 31 × 2")
	run("graphics.drm", events, "WARN", "Flip timeout × 2")
	for _, id := range []string{"gpu.nvidia.errors", "graphics.drm"} {
		run(id, `{"graphics.events":{"xid":{},"flip":0,"other":0}}`, "PASS", "")
		run(id, `{"graphics.events":null}`, "UNKNOWN", "")
	}
	run("graphics.opengl", `{"graphics.opengl":[],"graphics.display":{"x11":false,"wayland":true}}`, "UNKNOWN", "DISPLAY")
	run("graphics.vulkan", `{"graphics.vulkan":{"icds":[],"devices":[],"error":"missing"}}`, "UNKNOWN", "vulkan-tools")
	run("graphics.vulkan", `{"graphics.vulkan":{"icds":[],"devices":[],"error":"query"},"graphics.display":{"x11":false,"wayland":false}}`, "UNKNOWN", "WAYLAND_DISPLAY")
	run("graphics.session", `{"graphics.session":"wayland"}`, "INFO", "Wayland")
	run("graphics.displays", `{"graphics.displays":{"source":"XWayland","outputs":["DP-1"]}}`, "INFO", "DP-1")
	run("graphics.vulkan", `{"graphics.vulkan":{"icds":["amd.json"],"devices":["AMD"]}}`, "INFO", "AMD")
	run("graphics.vulkan", `{"graphics.vulkan":{"icds":["amd.json"],"devices":[]}}`, "UNKNOWN", "amd.json")
	run("graphics.opengl", `{"graphics.opengl":["llvmpipe"]}`, "WARN", "llvmpipe")
	run("graphics.opengl", `{"graphics.opengl":["Intel"]}`, "INFO", "Intel")
	for _, entry := range a.Entries {
		if entry.Category == "gpu" || entry.Category == "graphics" {
			run(entry.ID, "{}", "UNKNOWN", "")
		}
	}
}
