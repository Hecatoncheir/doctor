package host

import (
	"encoding/xml"
	"math"
	"strconv"
	"strings"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Отбираем поля XML явно. Имена процессов, UUID и серийные номера в факты не попадают.
type nvidiaCard struct {
	PCI         string        `xml:"id,attr"`
	Model       string        `xml:"product_name"`
	Usage       string        `xml:"utilization>gpu_util"`
	Used        string        `xml:"fb_memory_usage>used"`
	Total       string        `xml:"fb_memory_usage>total"`
	Temperature string        `xml:"temperature>gpu_temp"`
	Slowdown    string        `xml:"temperature>gpu_temp_slow_threshold"`
	Power       string        `xml:"gpu_power_readings>instant_power_draw"`
	Average     string        `xml:"gpu_power_readings>average_power_draw"`
	LegacyPower string        `xml:"power_readings>power_draw"`
	Limit       string        `xml:"gpu_power_readings>current_power_limit"`
	LegacyLimit string        `xml:"power_readings>power_limit"`
	Events      nvidiaReasons `xml:"clocks_event_reasons"`
	Throttle    nvidiaReasons `xml:"clocks_throttle_reasons"`
	Processes   []struct {
		PID    string `xml:"pid"`
		Memory string `xml:"used_memory"`
	} `xml:"processes>process_info"`
}

type nvidiaReasons struct {
	Fields []struct {
		XMLName xml.Name
		Value   string `xml:",chardata"`
	} `xml:",any"`
}

func (g *gpuSnapshot) addNVIDIA(data []byte) {
	var info struct {
		Cards []nvidiaCard `xml:"gpu"`
	}
	if xml.Unmarshal(data, &info) != nil {
		return
	}
	for _, card := range info.Cards {
		pci := strings.ToLower(card.PCI)
		if len(pci) == len("00000000:01:00.0") {
			pci = strings.TrimPrefix(pci, "0000")
		}
		for i, device := range g.devices {
			if device.PCI != pci || device.Driver != "nvidia" {
				continue
			}
			if card.Model != "" {
				g.devices[i].Model = card.Model
			}
			g.readings[i] = card.reading(pci)
			g.processes = append(g.processes, card.processes(pci)...)
		}
	}
}

func (c nvidiaCard) reading(pci string) p.GPUReading {
	return p.GPUReading{
		PCI: pci, Usage: quantity("%", c.Usage), Used: mib(c.Used), Total: mib(c.Total),
		Temperature: quantity("C", c.Temperature), Slowdown: quantity("C", c.Slowdown),
		Power: quantity("W", c.Power, c.Average, c.LegacyPower), Limit: quantity("W", c.Limit, c.LegacyLimit),
		Reasons: activeReasons(c.Events, c.Throttle),
	}
}

func (c nvidiaCard) processes(pci string) []p.VRAMProcess {
	var values []p.VRAMProcess
	for _, proc := range c.Processes {
		pid, err := strconv.Atoi(proc.PID)
		v := mib(proc.Memory)
		if err == nil && pid > 0 && v != nil {
			values = append(values, p.VRAMProcess{PCI: pci, PID: pid, Bytes: *v})
		}
	}
	return values
}

func activeReasons(groups ...nvidiaReasons) []string {
	var reasons []string
	for _, group := range groups {
		for _, field := range group.Fields {
			key := strings.TrimPrefix(strings.TrimPrefix(field.XMLName.Local, "clocks_event_reason_"), "clocks_throttle_reason_")
			if field.Value != "Active" && field.Value != "Not Active" {
				continue
			}
			if reasons == nil {
				reasons = []string{}
			}
			if field.Value == "Active" {
				reasons = append(reasons, key)
			}
		}
	}
	return reasons
}

func quantity(unit string, values ...string) *float64 {
	for _, raw := range values {
		f := strings.Fields(raw)
		if len(f) != 2 || f[1] != unit {
			continue
		}
		v, err := strconv.ParseFloat(f[0], 64)
		if err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
			return &v
		}
	}
	return nil
}

func mib(value string) *uint64 {
	v := quantity("MiB", value)
	if v == nil || *v < 0 || *v >= 1<<44 {
		return nil
	}
	return new(uint64(*v * (1 << 20)))
}
