package host

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type gpuSnapshot struct {
	devices   []p.GPU
	readings  []p.GPUReading
	processes []p.VRAMProcess
}

func collectGPUs(ctx context.Context, root string) *gpuSnapshot {
	g := &gpuSnapshot{devices: []p.GPU{}, readings: []p.GPUReading{}, processes: []p.VRAMProcess{}}
	paths, _ := filepath.Glob(filepath.Join(root, "*"))
	nvidia := false
	for _, path := range paths {
		if !strings.HasPrefix(sysValue(path, "class"), "0x03") {
			continue
		}
		device := pciGPU(path)
		g.devices = append(g.devices, device)
		g.readings = append(g.readings, sysGPU(path, device.PCI))
		if device.Driver == "nvidia" && sysValue(path, "power/runtime_status") != "suspended" {
			nvidia = true
		}
	}
	if nvidia {
		if data, err := run(ctx, "nvidia-smi", "-q", "-x"); err == nil {
			g.addNVIDIA(data)
		}
	}
	return g
}

func pciGPU(path string) p.GPU {
	vendor := sysValue(path, "vendor")
	switch vendor {
	case "0x1002":
		vendor = "AMD"
	case "0x10de":
		vendor = "NVIDIA"
	case "0x8086":
		vendor = "Intel"
	}
	d := p.GPU{PCI: filepath.Base(path), Vendor: vendor, Model: sysValue(path, "product_name")}
	if d.Model == "" {
		d.Model = sysValue(path, "device")
	}
	if link, err := os.Readlink(filepath.Join(path, "driver")); err == nil {
		d.Driver = filepath.Base(link)
	}
	if d.Driver == "nvidia" {
		d.Kernel = sysValue("/sys/module/nvidia", "version")
		link, _ := filepath.EvalSymlinks("/usr/lib/libnvidia-ml.so.1")
		if v, ok := strings.CutPrefix(filepath.Base(link), "libnvidia-ml.so."); ok && strings.Contains(v, ".") {
			d.NVML = v
		}
	}
	return d
}

func sysGPU(path, pci string) p.GPUReading {
	r := p.GPUReading{PCI: pci}
	r.Usage = scaled(path, "gpu_busy_percent", 1)
	r.Used = byteCount(path, "mem_info_vram_used")
	r.Total = byteCount(path, "mem_info_vram_total")
	sensors, _ := filepath.Glob(filepath.Join(path, "hwmon/hwmon*"))
	for _, dir := range sensors {
		if r.Temperature == nil {
			r.Temperature = scaled(dir, "temp1_input", 1000)
		}
		if r.Power == nil {
			r.Power = scaled(dir, "power1_average", 1e6)
		}
		if r.Power == nil {
			r.Power = scaled(dir, "power1_input", 1e6)
		}
		if r.Limit == nil {
			r.Limit = scaled(dir, "power1_cap", 1e6)
		}
	}
	return r
}

func scaled(path, key string, divisor float64) *float64 {
	v, err := strconv.ParseInt(sysValue(path, key), 10, 64)
	if err != nil {
		return nil
	}
	return new(float64(v) / divisor)
}

func byteCount(path, key string) *uint64 {
	v, err := strconv.ParseUint(sysValue(path, key), 10, 64)
	if err != nil {
		return nil
	}
	return &v
}
