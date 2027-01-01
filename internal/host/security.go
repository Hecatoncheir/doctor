package host

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

func security(ctx context.Context, id string) ([]facts.Device, error) {
	switch id {
	case "security.secureboot":
		return secureBoot("/sys/firmware/efi")
	case "security.tpm":
		return tpmDevices("/sys/class/tpm")
	case "security.firewall":
		return serviceStates(ctx, "nftables.service", "firewalld.service", "ufw.service", "iptables.service", "ip6tables.service")
	case "security.autoupdates":
		return serviceStates(ctx, "pacman-update.timer", "arch-update.timer", "dnf-automatic.timer", "dnf5-automatic.timer", "apt-daily-upgrade.timer", "unattended-upgrades.service")
	case "security.encryption":
		raw, err := run(ctx, "lsblk", "-J", "--tree", "-o", "TYPE,MOUNTPOINTS")
		if err != nil {
			return nil, err
		}
		return cryptLayers(raw)
	case "security.lsm":
		return linuxSecurity("/sys")
	case "security.audit":
		return auditPackages(ctx)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	switch id {
	case "security.certificates":
		return certificateDates(filepath.Join(config, "doctor", "certificates"), time.Now())
	case "security.backups":
		return backupStatus(ctx, filepath.Join(config, "doctor", "backup.json"), time.Now())
	}
	return nil, fmt.Errorf("неизвестный источник")
}

func secureBoot(root string) ([]facts.Device, error) {
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return []facts.Device{}, nil
	}
	const key = "SecureBoot-8be4df61-93ca-11d2-aa0d-00e098032b8c"
	data, err := os.ReadFile(filepath.Join(root, "efivars", key))
	if err != nil || len(data) != 5 || data[4] > 1 {
		return nil, fmt.Errorf("переменная SecureBoot недоступна")
	}
	return []facts.Device{{Name: "Secure Boot", State: []string{"disabled", "enabled"}[data[4]]}}, nil
}

func tpmDevices(root string) ([]facts.Device, error) {
	dirs, err := subdirs(root)
	result := []facts.Device{}
	for _, dir := range dirs {
		version := sysValue(dir, "tpm_version_major")
		if version != "1" && version != "2" {
			version = "?"
		}
		result = append(result, facts.Device{Name: filepath.Base(dir), State: "TPM " + version})
	}
	return result, err
}

func serviceStates(ctx context.Context, units ...string) ([]facts.Device, error) {
	args := []string{"show", "--no-pager", "-p", "Id", "-p", "LoadState", "-p", "ActiveState"}
	data, err := run(ctx, "systemctl", append(args, units...)...)
	if err != nil && len(data) == 0 {
		return nil, fmt.Errorf("статус служб systemd недоступен")
	}
	return parseServices(string(data), units)
}

func parseServices(raw string, units []string) ([]facts.Device, error) {
	result := []facts.Device{}
	for block := range strings.SplitSeq(strings.TrimSpace(raw), "\n\n") {
		v := propertiesMap(block)
		if !slices.Contains(units, v["Id"]) || v["LoadState"] == "" || v["ActiveState"] == "" {
			return nil, fmt.Errorf("неполный ответ systemd")
		}
		if v["LoadState"] == "not-found" {
			continue
		}
		result = append(result, facts.Device{Name: v["Id"], State: v["ActiveState"]})
	}
	return result, nil
}

func propertiesMap(text string) map[string]string {
	result := map[string]string{}
	for line := range strings.Lines(text) {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok {
			result[k] = v
		}
	}
	return result
}

type blockNode struct {
	Type     string      `json:"type"`
	Mounts   []string    `json:"mountpoints"`
	Children []blockNode `json:"children"`
}

func cryptLayers(raw []byte) ([]facts.Device, error) {
	var tree struct {
		Devices []blockNode `json:"blockdevices"`
	}
	if json.Unmarshal(raw, &tree) != nil || len(tree.Devices) == 0 {
		return nil, fmt.Errorf("нет дерева блочных устройств")
	}
	layers := map[string]bool{}
	for _, node := range tree.Devices {
		node.collect(layers, false)
	}
	result := []facts.Device{}
	for _, mount := range []string{"/", "/boot", "/efi", "/boot/efi", "/home", "/var", "[SWAP]"} {
		if encrypted, ok := layers[mount]; ok {
			state := "no-crypt-layer"
			if encrypted {
				state = "crypt"
			}
			result = append(result, facts.Device{Name: mount, State: state})
		}
	}
	if _, ok := layers["/"]; !ok {
		return nil, fmt.Errorf("нет сведений о системном томе")
	}
	return result, nil
}

func (n blockNode) collect(layers map[string]bool, encrypted bool) {
	encrypted = encrypted || n.Type == "crypt"
	for _, m := range n.Mounts {
		prev, ok := layers[m]
		layers[m] = encrypted && (!ok || prev)
	}
	for _, child := range n.Children {
		child.collect(layers, encrypted)
	}
}

func linuxSecurity(root string) ([]facts.Device, error) {
	list := strings.Split(sysValue(root, "kernel/security/lsm"), ",")
	modes := map[string]string{"selinux": sysValue(root, "fs/selinux/enforce"), "apparmor": sysValue(root, "module/apparmor/parameters/enabled")}
	if list[0] == "" && modes["selinux"] == "" && modes["apparmor"] == "" {
		return nil, fmt.Errorf("список модулей безопасности недоступен")
	}
	result := []facts.Device{}
	for _, name := range []string{"selinux", "apparmor"} {
		state := "unknown"
		if list[0] != "" {
			state = "disabled"
		}
		if slices.Contains(list, name) {
			state = "active"
		}
		switch modes[name] {
		case "1":
			state = "enforcing"
		case "0":
			state = "permissive"
		case "Y":
			state = "enabled"
		case "N":
			state = "disabled"
		}
		result = append(result, facts.Device{Name: name, State: state})
	}
	return result, nil
}

func auditPackages(ctx context.Context) ([]facts.Device, error) {
	raw, err := run(ctx, "arch-audit", "-qq", "--color", "never")
	if err != nil {
		return nil, fmt.Errorf("не удалось получить отчёт arch-audit")
	}
	items := []facts.Device{}
	for _, name := range strings.Fields(string(raw)) {
		if !baseName.MatchString(name) {
			return nil, fmt.Errorf("неожиданный формат arch-audit")
		}
		items = append(items, facts.Device{Name: name, State: "arch-audit"})
	}
	return items, nil
}

func backupStatus(ctx context.Context, file string, now time.Time) ([]facts.Device, error) {
	raw, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		timers, err := serviceStates(ctx, "borgmatic.timer", "restic-backup.timer", "btrbk.timer")
		if err != nil {
			return nil, err
		}
		for i, timer := range timers {
			name := strings.TrimSuffix(timer.Name, ".timer") + ".service"
			timers[i].Values = readServiceAge(ctx, name, now)
		}
		return timers, nil
	}
	if err != nil {
		return nil, fmt.Errorf("нет доступа к backup.json")
	}
	return backupAge(raw, now)
}

func backupAge(raw []byte, now time.Time) ([]facts.Device, error) {
	var b struct {
		Enabled  *bool      `json:"enabled"`
		Success  *time.Time `json:"last_success"`
		MaxHours int        `json:"max_age_hours"`
	}
	if json.Unmarshal(raw, &b) != nil || b.Enabled == nil || b.MaxHours < 0 || (b.Success != nil && b.Success.After(now)) {
		return nil, fmt.Errorf("неверные настройки или время в backup.json")
	}
	if b.MaxHours == 0 {
		b.MaxHours = 168
	}
	state := "disabled"
	if *b.Enabled {
		state = "enabled"
	}
	v := map[string]float64{"max_age_hours": float64(b.MaxHours)}
	if b.Success != nil {
		v["hours"] = now.Sub(*b.Success).Hours()
	}
	return []facts.Device{{Name: "backup", State: state, Values: v}}, nil
}

func readServiceAge(ctx context.Context, name string, now time.Time) map[string]float64 {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "systemctl", "show", name, "-p", "Result", "-p", "ExecMainStatus", "-p", "ExecMainExitTimestamp")
	cmd.Env = append(os.Environ(), "LC_ALL=C", "TZ=UTC")
	cmd.WaitDelay = time.Second
	data, err := cmd.Output()
	if err != nil {
		return nil
	}
	return serviceAge(propertiesMap(string(data)), now)
}

func serviceAge(props map[string]string, now time.Time) map[string]float64 {
	if props["Result"] != "success" || props["ExecMainStatus"] != "0" {
		return nil
	}
	timestamp, err := time.Parse("Mon 2006-01-02 15:04:05 UTC", props["ExecMainExitTimestamp"])
	if err != nil || timestamp.After(now) {
		return nil
	}
	return map[string]float64{"hours": now.Sub(timestamp).Hours()}
}
