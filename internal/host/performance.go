package host

import (
	"context"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Первые восемь полей уже включают guest и guest_nice в user и nice.
// Время ожидания ввода-вывода не считаем занятостью процессора.
func cpuTimes(raw string) (map[string]p.CPUTime, error) {
	result := map[string]p.CPUTime{}
	for line := range strings.Lines(raw) {
		fields := strings.Fields(line)
		if len(fields) == 0 || !strings.HasPrefix(fields[0], "cpu") {
			break
		}
		if len(fields) < 9 {
			return nil, fmt.Errorf("неполные счётчики %s", fields[0])
		}
		var v p.CPUTime
		for i, s := range fields[1:9] {
			n, err := strconv.ParseUint(s, 10, 64)
			if err != nil {
				return nil, err
			}
			v.Total += n
			if i != 3 && i != 4 {
				v.Busy += n
			}
		}
		result[fields[0]] = v
	}
	if _, ok := result["cpu"]; !ok {
		return nil, fmt.Errorf("нет общих счётчиков CPU")
	}
	return result, nil
}

func readCPU() (map[string]p.CPUTime, error) {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return nil, err
	}
	return cpuTimes(string(raw))
}

func cpuUsage(ctx context.Context) (p.CPUUsage, error) {
	var sample p.CPUUsage
	var err error
	sample.Before, err = readCPU()
	if err != nil {
		return sample, err
	}
	select {
	case <-ctx.Done():
		return sample, ctx.Err()
	case <-time.After(200 * time.Millisecond):
	}
	sample.After, err = readCPU()
	return sample, err
}

func averages(fields []string) ([3]float64, error) {
	var result [3]float64
	if len(fields) < 3 {
		return result, fmt.Errorf("нет трёх средних значений")
	}
	for i := range result {
		n, err := strconv.ParseFloat(fields[i], 64)
		if err != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
			return result, fmt.Errorf("неверное среднее значение")
		}
		result[i] = n
	}
	return result, nil
}

func loadAverage() (p.Load, error) {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return p.Load{}, err
	}
	v, err := averages(strings.Fields(string(raw)))
	return p.Load{Averages: v, CPUs: runtime.NumCPU()}, err
}

func parsePressure(result p.Pressure, resource, raw string) {
	for line := range strings.Lines(raw) {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		mode := fields[0]
		if mode != "some" && (mode != "full" || resource == "cpu") {
			continue
		}
		values := map[string]string{}
		for _, field := range fields[1:] {
			key, value, _ := strings.Cut(field, "=")
			values[key] = value
		}
		v, err := averages([]string{values["avg10"], values["avg60"], values["avg300"]})
		if err == nil && max(v[0], v[1], v[2]) <= 100 {
			result[resource+"."+mode] = v
		}
	}
}

func pressure() p.Pressure {
	result := p.Pressure{}
	for _, resource := range []string{"cpu", "io", "memory"} {
		if raw, err := os.ReadFile("/proc/pressure/" + resource); err == nil {
			parsePressure(result, resource, string(raw))
		}
	}
	return result
}
