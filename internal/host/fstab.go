package host

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func fstab() ([]p.FstabEntry, error) {
	entries, err := os.ReadFile("/etc/fstab")
	if err != nil {
		return nil, err
	}
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil, err
	}
	return parseFstab(string(entries), string(mounts), filepath.EvalSymlinks), nil
}

func currentSources(mounts string) map[string]string {
	result := map[string]string{}
	for line := range strings.Lines(mounts) {
		left, right, ok := strings.Cut(line, " - ")
		fields, fs := strings.Fields(left), strings.Fields(right)
		if !ok || len(fields) < 6 || len(fs) < 2 || fs[0] == "autofs" {
			continue
		}
		result[unescapeMount.Replace(fields[4])] = unescapeMount.Replace(fs[1])
	}
	return result
}

// Только локальные имена устройств. Сетевые пути и параметры монтирования не проверяются.
func fstabSource(raw string) string {
	name := unescapeMount.Replace(raw)
	if strings.HasPrefix(name, "/dev/") && filepath.Clean(name) == name {
		return name
	}
	key, value, ok := strings.Cut(name, "=")
	if !ok {
		return ""
	}
	switch key {
	case "UUID", "PARTUUID", "LABEL", "PARTLABEL":
	default:
		return ""
	}
	value = strings.Trim(value, "\"'")
	if value == "" || value == "." || value == ".." || strings.Contains(value, "/") {
		return ""
	}
	value = strings.NewReplacer(" ", `\x20`, "\t", `\x09`).Replace(value)
	return filepath.Join("/dev/disk/by-"+strings.ToLower(key), value)
}

func parseFstab(entries, mounts string, resolve func(string) (string, error)) []p.FstabEntry {
	sources := currentSources(mounts)
	result := []p.FstabEntry{}
	for i, line := range strings.Split(entries, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		source := fstabSource(f[0])
		if source == "" {
			continue
		}
		if len(f) < 4 {
			result = append(result, p.FstabEntry{Line: i + 1, Invalid: true})
			continue
		}
		options := strings.Split(f[3], ",")
		if f[2] == "swap" || slices.Contains(options, "noauto") || slices.Contains(options, "_netdev") || slices.Contains(options, "bind") {
			continue
		}
		path := filepath.Clean(unescapeMount.Replace(f[1]))
		entry := p.FstabEntry{Line: i + 1, Path: mountLabel(path), Optional: slices.Contains(options, "nofail") || slices.Contains(options, "x-systemd.automount")}
		mounted, ok := sources[path]
		entry.Mounted = ok
		entry.Invalid = !filepath.IsAbs(path)
		actual, err := resolve(source)
		switch {
		case errors.Is(err, os.ErrNotExist):
			entry.Present = new(false)
		case err == nil:
			entry.Present = new(true)
			if other, err := resolveDevice(mounted, resolve); err == nil {
				entry.Matches = new(actual == other)
			}
		}
		result = append(result, entry)
	}
	return result
}

func resolveDevice(name string, resolve func(string) (string, error)) (string, error) {
	if !strings.HasPrefix(name, "/dev/") {
		return "", os.ErrNotExist
	}
	return resolve(name)
}
