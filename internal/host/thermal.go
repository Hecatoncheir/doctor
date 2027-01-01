package host

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Данные принадлежат одному Schedule. Идентификаторы sysfs остаются на хосте.
type ThermalHistory struct {
	last    time.Time
	load    thermalLoad
	samples map[channelKey][]thermalSample
}
type channelKey struct{ chip, model, label, input string }
type thermalSample struct {
	at    time.Time
	value float64
	busy  *float64
}
type diskLoad struct {
	device os.FileInfo
	busy   *uint64
}
type thermalLoad struct {
	cpu   p.CPUTime
	disks map[string]diskLoad
}

func loadSnapshot() thermalLoad {
	cpus, _ := readCPU()
	l := thermalLoad{cpu: cpus["cpu"], disks: map[string]diskLoad{}}
	dirs, _ := filepath.Glob(controllers + "/nvme*")
	for _, dir := range dirs {
		addr := pciAddress.FindStringSubmatch(sysValue(dir, "address"))
		if addr == nil {
			continue
		}
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		disk := diskLoad{device: info}
		// Несколько пространств имён могут работать одновременно. Их проценты не складываем.
		files, _ := filepath.Glob(filepath.Join(dir, filepath.Base(dir)+"n*", "stat"))
		if len(files) == 1 {
			fields := strings.Fields(sysValue(filepath.Dir(files[0]), "stat"))
			if len(fields) >= 10 {
				if n, err := strconv.ParseUint(fields[9], 10, 64); err == nil {
					disk.busy = &n
				}
			}
		}
		l.disks["nvme-pci-"+addr[1]+addr[2]] = disk
	}
	return l
}

func utilization(a, b p.CPUTime) *float64 {
	if b.Total <= a.Total || b.Busy < a.Busy {
		return nil
	}
	pct := min(100., 100*float64(b.Busy-a.Busy)/float64(b.Total-a.Total))
	return &pct
}

func (h *ThermalHistory) observe(readings []facts.Temperature, now time.Time, load thermalLoad) {
	elapsed := now.Sub(h.last)
	if elapsed < time.Millisecond || elapsed > 7*time.Second {
		*h = ThermalHistory{}
	}
	next := make(map[channelKey][]thermalSample, len(readings))
	for i := range readings {
		t := &readings[i]
		key := channelKey{t.Chip, t.Device, t.Label, t.Channel}
		past := h.samples[key]
		series := &facts.ThermalSeries{}
		t.Series = series
		if strings.HasPrefix(t.Chip, "nvme-") {
			old, disk := h.load.disks[t.Chip], load.disks[t.Chip]
			if disk.device == nil {
				t.Series = nil
				continue
			}
			if old.device == nil || !os.SameFile(old.device, disk.device) {
				past = nil
			} else if len(past) > 0 && old.busy != nil && disk.busy != nil {
				series.DiskBusy = utilization(p.CPUTime{Busy: *old.busy}, p.CPUTime{Busy: *disk.busy, Total: uint64(elapsed.Milliseconds())})
			}
		} else if len(past) > 0 && (strings.HasPrefix(t.Chip, "k10temp-") || strings.HasPrefix(t.Chip, "coretemp-")) && h.load.cpu.Total != 0 {
			series.CPUBusy = utilization(h.load.cpu, load.cpu)
		}
		for _, point := range past {
			series.Previous = append(series.Previous, facts.ThermalPoint{AgeMS: now.Sub(point.at).Milliseconds(), Celsius: point.value, DiskBusy: point.busy})
		}
		// Частые ручные обновления не должны вытеснять последние полминуты.
		if len(past) > 0 && now.Sub(past[0].at) < 2*time.Second {
			past[0].value = min(past[0].value, t.Celsius)
			// Для объединённого интервала не утверждаем, что нагрузка была низкой.
			past[0].busy = nil
		} else {
			past = append([]thermalSample{{now, t.Celsius, series.DiskBusy}}, past[:min(len(past), 15)]...)
		}
		next[key] = past
	}
	h.last, h.samples, h.load = now, next, load
}
