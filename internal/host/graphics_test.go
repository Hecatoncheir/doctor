package host

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestGPUFiles(t *testing.T) {
	root := t.TempDir()
	write := func(file, value string) {
		path := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("0000:01:00.0/class", "0x030000")
	write("0000:01:00.0/vendor", "0x1002")
	write("0000:01:00.0/device", "0x731f")
	write("0000:01:00.0/gpu_busy_percent", "0")
	write("0000:01:00.0/mem_info_vram_used", "1024")
	write("0000:01:00.0/mem_info_vram_total", "8192")
	write("0000:01:00.0/hwmon/hwmon1/temp1_input", "52300")
	write("0000:01:00.0/hwmon/hwmon1/power1_average", "70500000")
	write("0000:02:00.0/class", "0x038000")
	write("0000:02:00.0/vendor", "0x8086")
	write("0000:02:00.0/gpu_busy_percent", "N/A")
	write("0000:03:00.0/class", "0x040300")
	g := collectGPUs(t.Context(), root)
	if len(g.devices) != 2 || g.devices[0].Vendor != "AMD" || g.devices[1].Vendor != "Intel" {
		t.Fatal(g.devices)
	}
	v := g.readings[0]
	if *v.Usage != 0 || *v.Used != 1024 || *v.Total != 8192 || *v.Temperature != 52.3 || *v.Power != 70.5 || g.readings[1].Usage != nil {
		t.Fatal(g.readings)
	}
	if v.Reasons != nil || v.Limit != nil {
		t.Fatal(v)
	}
}

func TestNvidiaSample(t *testing.T) {
	g := &gpuSnapshot{devices: []p.GPU{{PCI: "0000:03:00.0", Driver: "nvidia"}, {PCI: "0000:ab:00.0", Driver: "nvidia"}}, readings: make([]p.GPUReading, 2)}
	g.addNVIDIA([]byte("bad"))
	g.addNVIDIA([]byte(`<nvidia_smi_log><gpu id="00000000:AB:00.0">
	<product_name>RTX</product_name><serial>SECRET</serial>
	<utilization><gpu_util>0 %</gpu_util></utilization>
	<temperature><gpu_temp>79.2 C</gpu_temp><gpu_temp_slow_threshold>N/A</gpu_temp_slow_threshold></temperature>
	<fb_memory_usage><used>1024 MiB</used><total>2048 MiB</total></fb_memory_usage>
	<gpu_power_readings><instant_power_draw>N/A</instant_power_draw><average_power_draw>12.5 W</average_power_draw></gpu_power_readings>
	<clocks_event_reasons><clocks_event_reason_gpu_idle>Not Active</clocks_event_reason_gpu_idle><clocks_event_reason_sw_power_cap>Active</clocks_event_reason_sw_power_cap></clocks_event_reasons>
	<processes><process_info><pid>21</pid><process_name>SECRET</process_name><used_memory>10 MiB</used_memory></process_info></processes>
	</gpu></nvidia_smi_log>`))
	v := g.readings[1]
	if g.devices[0].Model != "" || g.devices[1].Model != "RTX" || v.Slowdown != nil || *v.Usage != 0 || *v.Temperature != 79.2 || *v.Power != 12.5 || *v.Used != 1<<30 || *v.Total != 2<<30 || !slices.Equal(v.Reasons, []string{"sw_power_cap"}) {
		t.Fatal(v)
	}
	if len(g.processes) != 1 || g.processes[0].Bytes != 10<<20 {
		t.Fatal(g.processes)
	}
	s := Sample{System: System{OS: "linux"}, gpus: g}
	in, err := s.Input(t.Context(), p.Manifest{Requires: []string{"gpu.telemetry", "gpu.devices"}})
	data, _ := json.Marshal(in)
	if err != nil || strings.Contains(string(data), "SECRET") || strings.Contains(string(data), "pid") {
		t.Fatal(err, string(data))
	}
}

func TestGraphicsParsers(t *testing.T) {
	v := parseGraphicsEvents("NVRM: Xid (PCI:0000:02:00): 79, GPU has fallen off the bus.\nNVRM: Xid (PCI:0000:02:00): 79\n[drm:a] *ERROR* Flip event timeout on head 1\ni915 GPU HANG\nusb *ERROR*\n")
	if v.XID["79"] != 2 || v.Flip != 1 || v.Other != 1 {
		t.Fatal(v)
	}
	if e := parseGraphicsEvents("normal"); len(e.XID)+e.Flip+e.Other != 0 {
		t.Fatal(e)
	}
	modes := activeModes("DP-1 connected primary\n   1920x1080  75.00 60.0*+\nDP-2 disconnected\n   800x600  60*")
	if !slices.Equal(modes, []string{"DP-1 · 1920x1080 · 60.0 Hz"}) {
		t.Fatal(modes)
	}
	if !slices.Equal(fieldValues("  deviceName    = Intel\n deviceUUID = private", "deviceName"), []string{"Intel"}) {
		t.Fatal("Vulkan")
	}
	if !slices.Equal(fieldValues("OpenGL renderer string: AMD\n", "OpenGL renderer string:"), []string{"AMD"}) {
		t.Fatal("OpenGL")
	}
	t.Setenv("DISPLAY", ":0")
	t.Setenv("XDG_SESSION_TYPE", "wayland")
	if sessionType() != "wayland" {
		t.Fatal("Wayland")
	}
	t.Setenv("XDG_SESSION_TYPE", "x11")
	if sessionType() != "x11" {
		t.Fatal("X11")
	}
}

func TestLocalSession(t *testing.T) {
	const session = "User=1000\nClass=user\nRemote=no\nActive=yes\nType=wayland"
	x11 := strings.Replace(session, "wayland", "x11", 1)
	for data, want := range map[string]string{
		session: "wayland", x11: "x11", session + "\n\n" + x11: "",
		strings.Replace(session, "1000", "42", 1):              "",
		strings.Replace(session, "Active=yes", "Active=no", 1): "",
		strings.Replace(session, "Remote=no", "Remote=yes", 1): "",
		"": "", strings.Replace(session, "Class=user", "Class=greeter", 1): "",
	} {
		if got := localSession(data, "1000"); got != want {
			t.Errorf("%q: %q", data, got)
		}
	}
}
