package host

import (
	"path/filepath"
	"strconv"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

const cpuRoot = "/sys/devices/system/cpu"

func frequencies() []p.CPUFrequency {
	paths, _ := filepath.Glob(cpuRoot + "/cpufreq/policy[0-9]*")
	values := []p.CPUFrequency{}
	for _, path := range paths {
		current, err := strconv.ParseUint(sysValue(path, "scaling_cur_freq"), 10, 64)
		if err != nil || current == 0 {
			continue
		}
		low, _ := strconv.ParseUint(sysValue(path, "cpuinfo_min_freq"), 10, 64)
		high, _ := strconv.ParseUint(sysValue(path, "cpuinfo_max_freq"), 10, 64)
		values = append(values, p.CPUFrequency{Policy: filepath.Base(path), Current: current, Min: low, Max: high})
	}
	return values
}

func cpuValues(pattern, file string) map[string]string {
	paths, _ := filepath.Glob(cpuRoot + "/" + pattern)
	values := map[string]string{}
	for _, path := range paths {
		if value := sysValue(path, file); value != "" {
			values[filepath.Base(path)] = value
		}
	}
	return values
}
