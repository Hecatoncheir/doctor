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

func temperatures(ctx context.Context, name string) (any, error) {
	data, err := run(ctx, "sensors", "-j")
	if err != nil {
		return nil, err
	}
	readings, err := parseSensors(data, chipModels(controllers))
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

var inputKey = regexp.MustCompile("^temp[0-9]+_input$")

func parseSensors(data []byte, models map[string]string) ([]p.Temperature, error) {
	var chips map[string]map[string]json.RawMessage
	if err := json.Unmarshal(data, &chips); err != nil {
		return nil, err
	}
	readings := []p.Temperature{}
	for chip, sensors := range chips {
		for label, raw := range sensors {
			for _, v := range temperatureInputs(raw) {
				readings = append(readings, p.Temperature{Chip: chip, Device: models[chip], Label: label, Celsius: v})
			}
		}
	}
	slices.SortFunc(readings, func(a, b p.Temperature) int {
		return cmp.Or(cmp.Compare(a.Chip, b.Chip), cmp.Compare(a.Label, b.Label), cmp.Compare(a.Celsius, b.Celsius))
	})
	return readings, nil
}

func temperatureInputs(raw json.RawMessage) []float64 {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return nil
	}
	var values []float64
	for key, field := range fields {
		var v *float64
		if inputKey.MatchString(key) && json.Unmarshal(field, &v) == nil && v != nil {
			values = append(values, *v)
		}
	}
	return values
}

var controllerName = regexp.MustCompile("^nvme[0-9]+$")

func nvmeHealth(ctx context.Context) ([]p.NVMeHealth, error) {
	dirs, err := os.ReadDir(controllers)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	result := []p.NVMeHealth{}
	for _, dir := range dirs {
		name := dir.Name()
		if !controllerName.MatchString(name) {
			continue
		}
		entry := nvmeController(filepath.Join(controllers, name))
		entry.SMART, entry.Error = readSMART(ctx, "/dev/"+name)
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
	if log.MediaErrors != nil && !digits.MatchString(log.MediaErrors.String()) {
		return nil, "invalid"
	}
	return &log, ""
}

var digits = regexp.MustCompile("^[0-9]+$")
