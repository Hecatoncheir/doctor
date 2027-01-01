package host

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

type property struct {
	Data json.RawMessage `json:"data"`
}
type properties map[string]property

func value[T any](props properties, key string) T {
	var v T
	_ = json.Unmarshal(props[key].Data, &v)
	return v
}

func bluetooth(ctx context.Context) ([]facts.Device, error) {
	if paths, _ := filepath.Glob("/sys/class/bluetooth/hci[0-9]"); len(paths) == 0 {
		return []facts.Device{}, nil
	}
	raw, err := run(ctx, "busctl", "--system", "--auto-start=no", "--json=short", "call", "org.bluez", "/", "org.freedesktop.DBus.ObjectManager", "GetManagedObjects")
	if err != nil {
		return nil, fmt.Errorf("BlueZ недоступен")
	}
	return bluezDevices(raw)
}

func bluezDevices(raw []byte) ([]facts.Device, error) {
	var response struct {
		Data []map[string]map[string]properties `json:"data"`
	}
	if json.Unmarshal(raw, &response) != nil || len(response.Data) != 1 {
		return nil, fmt.Errorf("нет данных BlueZ")
	}
	devices := response.Data[0]
	out := []facts.Device{}
	for _, path := range slices.Sorted(maps.Keys(devices)) {
		obj := devices[path]
		if adapter, ok := obj["org.bluez.Adapter1"]; ok {
			out = append(out, facts.Device{Name: "Bluetooth", State: fmt.Sprint(value[bool](adapter, "Powered"))})
		}
		if !value[bool](obj["org.bluez.Device1"], "Connected") {
			continue
		}
		d := facts.Device{Name: fmt.Sprintf("BT%d", len(out)), State: "connected"}
		if battery := obj["org.bluez.Battery1"]; battery != nil {
			if n := value[*int](battery, "Percentage"); n != nil && *n >= 0 && *n <= 100 {
				d.Values = map[string]float64{"capacity": float64(*n)}
			}
		}
		out = append(out, d)
	}
	return out, nil
}

func firmware(ctx context.Context) ([]facts.Device, error) {
	if _, err := exec.LookPath("fwupdmgr"); err != nil {
		return []facts.Device{}, nil
	}
	raw, err := run(ctx, "busctl", "--system", "--auto-start=no", "--json=short", "call", "org.freedesktop.fwupd", "/", "org.freedesktop.fwupd", "GetDevices")
	if err != nil {
		return nil, fmt.Errorf("служба fwupd недоступна")
	}
	return firmwareDevices(raw)
}

func firmwareDevices(raw []byte) ([]facts.Device, error) {
	var response struct {
		Data [][]properties `json:"data"`
	}
	if json.Unmarshal(raw, &response) != nil || len(response.Data) != 1 {
		return nil, fmt.Errorf("нет данных fwupd")
	}
	out := []facts.Device{}
	for _, dev := range response.Data[0] {
		name := label(value[string](dev, "Name"))
		version := label(value[string](dev, "Version"))
		if name != "" && version != "" {
			out = append(out, facts.Device{Name: name, State: version})
		}
	}
	return out, nil
}

func audio(ctx context.Context) ([]facts.Device, error) {
	result := []facts.Device{}
	active := false
	for _, service := range []string{"pipewire", "wireplumber"} {
		raw, err := run(ctx, "systemctl", "--user", "show", service+".service", "-p", "LoadState", "-p", "ActiveState", "--no-pager")
		if err != nil {
			return nil, fmt.Errorf("нет доступа к пользовательским службам")
		}
		if strings.Contains(string(raw), "LoadState=not-found") {
			continue
		}
		for line := range strings.Lines(string(raw)) {
			if state, ok := strings.CutPrefix(strings.TrimSpace(line), "ActiveState="); ok {
				result = append(result, facts.Device{Name: service, State: state})
				if service == "pipewire" && state == "active" {
					active = true
				}
			}
		}
	}
	if !active {
		return result, nil
	}
	raw, err := run(ctx, "pw-dump")
	if err != nil {
		return nil, fmt.Errorf("pw-dump недоступен")
	}
	nodes, err := audioNodes(raw)
	return append(result, nodes...), err
}

func audioNodes(data []byte) ([]facts.Device, error) {
	var rows []struct {
		Type string `json:"type"`
		Info struct {
			State string `json:"state"`
			Props struct {
				Class string `json:"media.class"`
			} `json:"props"`
		} `json:"info"`
	}
	if json.Unmarshal(data, &rows) != nil || rows == nil {
		return nil, fmt.Errorf("неверный ответ PipeWire")
	}
	var out []facts.Device
	for _, row := range rows {
		class := row.Info.Props.Class
		if row.Type != "PipeWire:Interface:Node" || class != "Audio/Sink" && class != "Audio/Source" && class != "Stream/Output/Audio" {
			continue
		}
		out = append(out, facts.Device{Name: class, State: label(row.Info.State)})
	}
	return out, nil
}
