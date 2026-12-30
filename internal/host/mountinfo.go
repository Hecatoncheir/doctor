package host

import (
	"path/filepath"
	"slices"
	"strings"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

var unescapeMount = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, "\\")

func parseMount(line string) (p.Mount, bool) {
	left, right, ok := strings.Cut(line, " - ")
	fields, fs := strings.Fields(left), strings.Fields(right)
	if !ok || len(fields) < 6 || len(fs) < 2 || !strings.HasPrefix(fs[1], "/dev/") {
		return p.Mount{}, false
	}
	switch fs[0] {
	case "squashfs", "iso9660", "autofs", "nfs", "nfs4", "cifs":
		return p.Mount{}, false
	}
	path := unescapeMount.Replace(fields[4])
	if !filepath.IsAbs(path) {
		return p.Mount{}, false
	}
	return p.Mount{Device: fields[2], Path: path, Type: fs[0], ReadOnly: slices.Contains(strings.Split(fields[5], ","), "ro")}, true
}

// Модуль получает привычные системные пути, без имён пользователей и томов.
func mountLabel(path string) string {
	switch path {
	case "/", "/home", "/boot", "/boot/efi", "/efi", "/var", "/var/log", "/opt", "/usr", "/tmp", "/srv", "/data", "/mnt", "/root":
		return path
	}
	for _, base := range []string{"/home", "/run/media", "/mnt", "/media", "/var"} {
		if strings.HasPrefix(path, base+"/") {
			return base + "/…"
		}
	}
	return "/…"
}
