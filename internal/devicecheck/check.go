package devicecheck

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/internal/systemcheck"
	"github.com/Hecatoncheir/doctor/sdk"
)

func Register(id, name, en string) {
	category, _, _ := strings.Cut(id, ".")
	c := sdk.Check{ID: id, Name: name, Version: "1.0.0", Category: category, Profiles: []string{"hardware"}, Platforms: []string{"linux"},
		Execution: &sdk.Execution{Cost: "periodic"}, Requires: []string{id}, Translations: sdk.Translations{"en": {
			"name": en, "empty": "No applicable devices or service", "missing": "Source unavailable", "rpm": "rpm",
			"cycles": "Cycles", "wear": "Wear", "speed": "Mbit/s", "events": "Events in the last 5000 journal entries this boot",
			"connected": "Connected", "on": "Enabled", "off": "Disabled", "alarm": "Alarm",
		}}, Run: func(in sdk.Input) sdk.Result { return evaluate(in, id, name) }}
	if id == "hardware.pcie" || id == "hardware.usb.events" {
		c.Version = "1.1.0"
	}
	if id == "hardware.pcie" {
		words := c.Translations["en"]
		words["allocation"] = "PCIe resource assignment failed during boot. Check bridge windows"
		words["probe_failed"] = "PCIe allocation and driver probe failed. Compare the previous boot"
		words["bound"] = "Driver now bound after a PCIe allocation error"
		words["removed"] = "Device no longer present after a PCIe allocation error"
		words["journal_missing"] = "PCIe allocation log unavailable"
	}
	switch id {
	case "hardware.fans", "hardware.cooling":
		c.Execution.Cost = "light"
		c.Monitoring = &sdk.Monitoring{Supported: true, Interval: 5}
	case "power.battery", "power.peripherals", "audio.errors", "hardware.usb.events":
		c.Monitoring = &sdk.Monitoring{Supported: true, Interval: 300}
	}
	sdk.Register(c)
}

func evaluate(in sdk.Input, id, name string) sdk.Result {
	if id == "audio.errors" || id == "hardware.usb.events" {
		return systemcheck.Events(in, id)
	}
	devices, err := sdk.Fact[[]facts.Device](in, id)
	if err != nil || devices == nil {
		return sdk.Unknown(in.Text("missing", "Источник недоступен"))
	}
	if len(devices) == 0 {
		return sdk.Skip(in.Text("empty", "Нет подходящих устройств или службы"))
	}
	r := sdk.Info(fmt.Sprintf("%s · %d", in.Text("name", name), len(devices)))
	for _, d := range devices {
		line, state := describe(in, id, d)
		if id == "hardware.pcie" && state == "WARN" && r.Status != "WARN" {
			r.Message = line
		}
		if state == "WARN" || (state == "UNKNOWN" && r.Status != "WARN") {
			r.Status = state
		}
		if len(r.Details) < 60 {
			r.Details = append(r.Details, line)
		}
	}

	if len(devices) == 1 {
		r.Message = r.Details[0]
		r.Details = nil
	}
	return r
}

func describe(in sdk.Input, id string, d facts.Device) (string, string) {
	v := d.Values
	text := d.Name
	state := "INFO"
	switch id {
	case "hardware.fans":
		if _, ok := v["input"]; !ok {
			return text + " · " + in.Text("missing", "Нет данных"), "UNKNOWN"
		}
		text += fmt.Sprintf(" · %.0f %s", v["input"], in.Text("rpm", "об/мин"))
		if v["alarm"] > 0 || v["fault"] > 0 || v["input"] < v["min"] {
			return text + " · " + in.Text("alarm", "Сигнал тревоги"), "WARN"
		}
	case "hardware.cooling":
		if _, ok := v["cur_state"]; !ok || v["max_state"] <= 0 {
			return text + " · " + in.Text("missing", "Нет данных"), "UNKNOWN"
		}
		text += fmt.Sprintf(" · %.0f / %.0f", v["cur_state"], v["max_state"])
	case "hardware.pcie":
		switch d.State {
		case "allocation":
			return text + " · " + in.Text("allocation", "При загрузке не выделены ресурсы PCIe. Проверьте окна моста"), "WARN"
		case "probe_failed":
			return text + " · " + in.Text("probe_failed", "Не выделены ресурсы PCIe, драйвер не запустился. Сравните с предыдущей загрузкой"), "WARN"
		case "bound":
			return text + " · " + in.Text("bound", "После ошибки выделения ресурсов PCIe драйвер подключён"), "INFO"
		case "removed":
			return text + " · " + in.Text("removed", "После ошибки PCIe устройство больше не обнаружено"), "INFO"
		case "journal_missing":
			return in.Text("journal_missing", "Нет доступа к журналу распределения ресурсов PCIe"), "UNKNOWN"
		}
		text += " · " + d.State
		if width, ok := v["current_link_width"]; ok {
			text += fmt.Sprintf(" ×%.0f", width)
			if v["max_link_width"] > 0 {
				text += fmt.Sprintf(" / ×%.0f", v["max_link_width"])
			}
		}
	case "hardware.usb":
		if speed, ok := v["speed"]; ok {
			text += fmt.Sprintf(" · %g %s", speed, in.Text("speed", "Мбит/с"))
		} else {
			state = "UNKNOWN"
		}
	case "hardware.bluetooth":
		switch d.State {
		case "true":
			text += " · " + in.Text("on", "Включён")
		case "false":
			text += " · " + in.Text("off", "Выключен")
		case "connected":
			text += " · " + in.Text("connected", "Подключено")
		}
		if n, ok := v["capacity"]; ok {
			text += fmt.Sprintf(" · %.0f %%", n)
		}
	case "power.battery", "power.peripherals":
		return battery(in, d)
	case "audio.pipewire":
		text += " · " + d.State
		if d.State == "failed" || d.State == "error" {
			state = "WARN"
		}
	default:
		text += " · " + d.State
	}
	return text, state
}

func battery(in sdk.Input, d facts.Device) (string, string) {
	v := d.Values
	state := "INFO"
	text := d.Name
	if d.State != "" {
		text += " · " + d.State
	}
	if n, ok := v["capacity"]; ok {
		text += fmt.Sprintf(" · %.0f %%", n)
	}
	if cycles, ok := v["cycle_count"]; ok {
		text += fmt.Sprintf(" · %s %.0f", in.Text("cycles", "Циклы"), cycles)
	}
	for _, key := range []string{"energy_full", "charge_full"} {
		full, design := v[key], v[key+"_design"]
		if full <= 0 || design <= 0 {
			continue
		}
		wear := max(0, 100-100*full/design)
		unit := "mWh"
		if key == "charge_full" {
			unit = "mAh"
		}
		text += fmt.Sprintf(" · %.0f / %.0f %s · %s %.1f %%", full/1000, design/1000, unit, in.Text("wear", "Износ"), wear)
		if wear >= 30 {
			state = "WARN"
		}
		break
	}
	if len(v) == 0 {
		return text + " · " + in.Text("missing", "Нет данных"), "UNKNOWN"
	}
	return text, state
}
