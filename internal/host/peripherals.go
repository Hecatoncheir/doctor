package host

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

func devices(ctx context.Context, id string) ([]facts.Device, error) {
	switch id {
	case "hardware.fans":
		return fans("/sys/class/hwmon")
	case "hardware.cooling":
		return cooling("/sys/class/thermal")
	case "hardware.board":
		return board("/sys/class/dmi/id", "/sys/firmware/efi")
	case "hardware.pcie":
		return pciLinks("/sys/bus/pci/devices")
	case "hardware.usb":
		return usbDevices("/sys/bus/usb/devices")
	case "hardware.bluetooth":
		return bluetooth(ctx)
	case "hardware.firmware":
		return firmware(ctx)
	case "power.peripherals":
		return batteries("/sys/class/power_supply", true)
	case "power.battery":
		return batteries("/sys/class/power_supply", false)
	case "power.profile":
		return powerProfile(ctx)
	case "audio.pipewire":
		return audio(ctx)
	}
	return nil, fmt.Errorf("источник оборудования недоступен")
}

func subdirs(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("нет доступа к каталогу оборудования")
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			paths = append(paths, filepath.Join(root, e.Name()))
		}
	}
	return paths, nil
}

func label(value string) string {
	text := strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, value)
	runes := []rune(strings.TrimSpace(text))
	return string(runes[:min(len(runes), 96)])
}

func readValues(dir string, keys ...string) map[string]float64 {
	v := map[string]float64{}
	for _, k := range keys {
		if value, err := strconv.ParseFloat(sysValue(dir, k), 64); err == nil && value >= 0 {
			v[k] = value
		}
	}
	return v
}

func fans(root string) ([]facts.Device, error) {
	paths, err := subdirs(root)
	result := []facts.Device{}
	for _, dir := range paths {
		files, _ := filepath.Glob(filepath.Join(dir, "fan*_input"))
		for _, file := range files {
			id := strings.TrimSuffix(filepath.Base(file), "_input")
			values := map[string]float64{}
			for _, k := range []string{"input", "min", "alarm", "fault"} {
				if n, err := strconv.ParseUint(sysValue(dir, id+"_"+k), 10, 32); err == nil {
					values[k] = float64(n)
				}
			}
			name := strings.TrimSpace(label(sysValue(dir, "name")) + " " + id)
			result = append(result, facts.Device{Name: name, Values: values})
		}
	}
	return result, err
}

func cooling(root string) ([]facts.Device, error) {
	paths, err := subdirs(root)
	result := []facts.Device{}
	for _, dir := range paths {
		if !strings.HasPrefix(filepath.Base(dir), "cooling_device") {
			continue
		}
		name := filepath.Base(dir) + " " + label(sysValue(dir, "type"))
		result = append(result, facts.Device{Name: name, Values: readValues(dir, "cur_state", "max_state")})
	}
	return result, err
}

func board(dir, efi string) ([]facts.Device, error) {
	result := []facts.Device{}
	for _, key := range []string{"board_vendor", "board_name", "bios_vendor", "bios_version", "bios_date"} {
		if value := label(sysValue(dir, key)); value != "" {
			result = append(result, facts.Device{Name: key, State: value})
		}
	}
	if _, err := os.Stat(efi); err == nil {
		result = append(result, facts.Device{Name: "UEFI", State: "EFI"})
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("DMI недоступен")
	}
	return result, nil
}

func pciLinks(root string) ([]facts.Device, error) {
	paths, err := subdirs(root)
	out := []facts.Device{}
	for _, dir := range paths {
		speed := sysValue(dir, "current_link_speed")
		if speed == "" || strings.HasPrefix(speed, "Unknown") {
			continue
		}
		out = append(out, facts.Device{Name: filepath.Base(dir), State: label(speed), Values: readValues(dir, "current_link_width", "max_link_width")})
	}
	return out, err
}

var usbPort = regexp.MustCompile(`^[0-9]+-[0-9]+([.][0-9]+)*$`)

func usbDevices(root string) ([]facts.Device, error) {
	paths, err := subdirs(root)
	out := []facts.Device{}
	for _, dir := range paths {
		port := filepath.Base(dir)
		if !usbPort.MatchString(port) {
			continue
		}
		id := sysValue(dir, "idVendor") + ":" + sysValue(dir, "idProduct")
		out = append(out, facts.Device{Name: port + " " + label(id), Values: readValues(dir, "speed")})
	}
	return out, err
}

func batteries(root string, peripheral bool) ([]facts.Device, error) {
	paths, err := subdirs(root)
	out := []facts.Device{}
	for _, dir := range paths {
		if sysValue(dir, "type") != "Battery" || sysValue(dir, "present") == "0" || (sysValue(dir, "scope") == "Device") != peripheral {
			continue
		}
		values := readValues(dir, "capacity", "cycle_count", "energy_full", "energy_full_design", "charge_full", "charge_full_design")
		out = append(out, facts.Device{Name: fmt.Sprintf("BAT%d", len(out)+1), State: label(sysValue(dir, "status")), Values: values})
	}
	return out, err
}

func powerProfile(ctx context.Context) ([]facts.Device, error) {
	active := sysValue("/sys/firmware/acpi", "platform_profile")
	if _, err := exec.LookPath("powerprofilesctl"); err == nil {
		out, err := run(ctx, "powerprofilesctl", "get")
		if err != nil && active == "" {
			return nil, fmt.Errorf("профиль питания недоступен")
		}
		if err == nil {
			active = label(string(out))
		}
	}
	if active == "" {
		return []facts.Device{}, nil
	}
	return []facts.Device{{Name: "ACPI / power-profiles-daemon", State: active}}, nil
}
