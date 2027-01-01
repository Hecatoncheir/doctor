package workstation

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func smallFile(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 {
		return ""
	}
	data, _ := io.ReadAll(io.LimitReader(file, 4<<20))
	return string(data)
}

func libraries(root string) []string {
	paths := []string{root}
	data := smallFile(filepath.Join(root, "steamapps/libraryfolders.vdf"))
	pattern := regexp.MustCompile(`(?i)"path"\s+"([^"]+)"`)
	seen := map[string]bool{filepath.Clean(root): true}
	for _, m := range pattern.FindAllStringSubmatch(data, 64) {
		p := filepath.Clean(m[1])
		if filepath.IsAbs(p) && !seen[p] && exists(filepath.Join(p, "steamapps")) {
			paths = append(paths, p)
			seen[p] = true
		}
	}
	return paths
}

func (d *Data) steam(home string) {
	d.binaries("steam wine wineserver protontricks")
	roots := []string{".local/share/Steam", ".steam/steam", ".var/app/com.valvesoftware.Steam/data/Steam"}
	for _, dir := range roots {
		root := filepath.Join(home, dir)
		if !exists(filepath.Join(root, "steamapps")) {
			continue
		}
		d.Present["steam"] = true
		paths := libraries(root)
		d.Values["libraries"] = int64(len(paths))
		d.proton(root, paths)
		break
	}
	d.Present["wine.default"] = exists(filepath.Join(home, ".wine/system.reg"))
	d.Present["wine.env"] = exists(os.Getenv("WINEPREFIX"))
	d.Values["wine.prefixes"] = glob(filepath.Join(home, "Games/*/system.reg"))
}

func (d *Data) proton(root string, libs []string) {
	// Отсутствие явной привязки не доказывает, что среда не нужна.
	config := strings.ToLower(smallFile(filepath.Join(root, "config/config.vdf")))
	pattern := regexp.MustCompile(`(?i)"name"\s+"([^"]+)"`)
	for _, lib := range libs {
		base := filepath.Join(lib, "steamapps")
		d.Values["prefixes"] += glob(filepath.Join(base, "compatdata/*/pfx"))
		apps, _ := filepath.Glob(filepath.Join(base, "appmanifest_*.acf"))
		d.Values["apps"] += int64(len(apps))
		for _, path := range apps[:min(len(apps), 3000)] {
			m := pattern.FindStringSubmatch(smallFile(path))
			if len(m) < 2 || !strings.HasPrefix(m[1], "Proton ") {
				continue
			}
			d.Values["proton"]++
			version := strings.ToLower(strings.TrimPrefix(m[1], "Proton "))
			if config != "" && !strings.Contains(config, "proton_"+version) && !strings.Contains(config, "proton "+version) {
				d.Values["proton.unmapped"]++
			}
		}
	}
	d.Values["proton.custom"] = glob(filepath.Join(root, "compatibilitytools.d/*/proton"))
}

func (d *Data) runtime(home string) {
	d.binaries("gamemoded gamemoderun mangohud gamescope lutris heroic wine vulkaninfo")
	d.Present["vulkan.64"] = exists("/usr/lib/libvulkan.so.1") || exists("/usr/lib/x86_64-linux-gnu/libvulkan.so.1")
	d.Present["vulkan.32"] = exists("/usr/lib32/libvulkan.so.1") || exists("/usr/lib/i386-linux-gnu/libvulkan.so.1")
	for _, component := range []string{"dxvk", "vkd3d"} {
		d.Present[component] = exists("/usr/share/"+component) || glob(filepath.Join(home, ".local/share/Steam/steamapps/common/Proton*/files/lib64/wine/"+component+"*")) > 0 || glob("/usr/lib/lib"+component+"*") > 0
	}
	d.Values["controllers"] = glob("/dev/input/js*")
}
