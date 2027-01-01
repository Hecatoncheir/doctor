package host

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

const controllers = "/sys/class/nvme"

func sysValue(dir, key string) string {
	data, _ := os.ReadFile(filepath.Join(dir, key))
	return strings.TrimSpace(string(data))
}

var pciAddress = regexp.MustCompile("^0000:([[:xdigit:]]{2}):([[:xdigit:]]{2})[.]0$")

func chipModels(root string) map[string]string {
	models := map[string]string{}
	dirs, _ := filepath.Glob(filepath.Join(root, "nvme*"))
	for _, dir := range dirs {
		addr := pciAddress.FindStringSubmatch(sysValue(dir, "address"))
		if addr != nil {
			models["nvme-pci-"+addr[1]+addr[2]] = sysValue(dir, "model")
		}
	}
	return models
}

func (s *Sample) temperatures(ctx context.Context, name string) (any, error) {
	s.sensorOnce.Do(func() {
		s.sensors, s.sensorErr = readTemperatures(ctx)
		if s.Thermal != nil {
			s.Thermal.observe(s.sensors, time.Now(), loadSnapshot())
		}
	})
	readings, err := s.sensors, s.sensorErr
	if err != nil || name == "hardware.sensors" {
		return readings, err
	}
	// Старые модули ожидают только числа.
	values := make([]float64, len(readings))
	for i, r := range readings {
		values[i] = r.Celsius
	}
	return values, nil
}

func readTemperatures(ctx context.Context) ([]facts.Temperature, error) {
	data, err := run(ctx, "sensors", "-j")
	if err != nil {
		return nil, err
	}
	return parseSensors(data, chipModels(controllers))
}

var inputKey = regexp.MustCompile("^temp[0-9]+_input$")

func parseSensors(data []byte, models map[string]string) ([]facts.Temperature, error) {
	var chips map[string]map[string]json.RawMessage
	if err := json.Unmarshal(data, &chips); err != nil {
		return nil, err
	}
	readings := []facts.Temperature{}
	for chip, sensors := range chips {
		for label, raw := range sensors {
			for _, v := range temperatureInputs(raw) {
				v.Chip, v.Device, v.Label = chip, models[chip], label
				readings = append(readings, v)
			}
		}
	}
	slices.SortFunc(readings, func(a, b facts.Temperature) int {
		return cmp.Or(cmp.Compare(a.Chip, b.Chip), cmp.Compare(a.Label, b.Label), cmp.Compare(a.Celsius, b.Celsius))
	})
	return readings, nil
}

func alarm(fields map[string]json.RawMessage, prefix string) bool {
	for _, suffix := range []string{"_alarm", "_max_alarm", "_crit_alarm", "_emergency_alarm"} {
		raw := fields[prefix+suffix]
		var n float64
		if string(raw) == "true" || json.Unmarshal(raw, &n) == nil && n > 0 {
			return true
		}
	}
	return false
}

func temperatureInputs(raw json.RawMessage) []facts.Temperature {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return nil
	}
	number := func(key string) *float64 {
		var n *float64
		if json.Unmarshal(fields[key], &n) != nil {
			return nil
		}
		return n
	}
	var values []facts.Temperature
	for key := range fields {
		if !inputKey.MatchString(key) {
			continue
		}
		if v := number(key); v != nil {
			prefix := strings.TrimSuffix(key, "_input")
			values = append(values, facts.Temperature{
				Temperature: p.Temperature{Celsius: *v},
				Channel:     prefix, Alarm: alarm(fields, prefix),
				Max:      number(prefix + "_max"),
				Critical: number(prefix + "_crit"),
			})
		}
	}
	return values
}

var controllerName = regexp.MustCompile("^nvme[0-9]+$")

func nvmeHealth(ctx context.Context) ([]facts.NVMe, error) {
	dirs, err := os.ReadDir(controllers)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	result := []facts.NVMe{}
	for _, dir := range dirs {
		name := dir.Name()
		if !controllerName.MatchString(name) {
			continue
		}
		entry := facts.NVMe{NVMeHealth: nvmeController(filepath.Join(controllers, name))}
		entry.SMART, entry.Error = readSMART(ctx, "/dev/"+name)
		if entry.SMART == nil {
			cachedSMART(ctx, &entry)
		}
		result = append(result, entry)
	}
	return result, nil
}

func nvmeController(dir string) p.NVMeHealth {
	d := p.NVMeHealth{Controller: filepath.Base(dir), Model: sysValue(dir, "model"), State: sysValue(dir, "state")}
	sensors, _ := filepath.Glob(filepath.Join(dir, "hwmon*"))
	for _, path := range sensors {
		if sysValue(path, "name") != "nvme" {
			continue
		}
		d.Temperature = scaled(path, "temp1_input", 1000)
		d.Max = scaled(path, "temp1_max", 1000)
		d.Critical = scaled(path, "temp1_crit", 1000)
		break
	}
	return d
}

func readSMART(ctx context.Context, path string) (*p.SMART, string) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	// Старая форма команды сохранена для nvme-cli 2.x.
	for _, args := range [][]string{{"log", "smart", path, "-o", "json"}, {"smart-log", path, "-o", "json"}} {
		cmd := exec.CommandContext(ctx, "nvme", args...)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		cmd.WaitDelay = time.Second
		data, err := cmd.Output()
		if ctx.Err() != nil {
			return nil, "timeout"
		}
		if err == nil {
			return decodeSMART(data)
		}
		if errors.Is(err, exec.ErrNotFound) {
			return nil, "missing_tool"
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			data = append(data, exit.Stderr...)
		}
		if errors.Is(err, os.ErrPermission) || denied(string(data)) {
			return nil, "permission"
		}
	}
	return nil, "unavailable"
}

func denied(s string) bool {
	return strings.Contains(s, "Permission denied") || strings.Contains(s, "Operation not permitted")
}

func decodeSMART(data []byte) (*p.SMART, string) {
	var log p.SMART
	if denied(string(data)) {
		return nil, "permission"
	}
	if json.Unmarshal(data, &log) != nil {
		return nil, "invalid"
	}
	if log.Warning == nil && log.Used == nil && log.Spare == nil && log.Threshold == nil && log.MediaErrors == nil {
		return nil, "invalid"
	}
	if log.MediaErrors != nil && !digits.MatchString(log.MediaErrors.String()) {
		return nil, "invalid"
	}
	return &log, ""
}

var digits = regexp.MustCompile("^[0-9]+$")
