package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Только локальная сессия владельца процесса. Не берём окружение из /proc.
func restoreMCPSession(ctx context.Context) {
	uid := os.Getuid()
	if uid <= 0 || os.Geteuid() != uid || os.Getenv("SSH_CONNECTION") != "" {
		return
	}
	runtimeDir := "/run/user/" + strconv.Itoa(uid)
	if explicit := os.Getenv("XDG_RUNTIME_DIR"); explicit != "" && explicit != runtimeDir {
		return
	}
	if !ownedPath(runtimeDir, uid, os.ModeDir) || !ownedPath(runtimeDir+"/bus", uid, os.ModeSocket) {
		return
	}
	bus := "unix:path=" + runtimeDir + "/bus"
	if explicit := os.Getenv("DBUS_SESSION_BUS_ADDRESS"); explicit != "" && explicit != bus {
		return
	}
	setMissing("XDG_RUNTIME_DIR", runtimeDir)
	setMissing("DBUS_SESSION_BUS_ADDRESS", bus)
	if os.Getenv("DISPLAY") != "" && os.Getenv("WAYLAND_DISPLAY") != "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/systemctl", "--user", "show-environment")
	cmd.WaitDelay = time.Second
	data, err := cmd.Output()
	if err != nil {
		return
	}
	session := localDisplayVars(string(data), runtimeDir, uid)
	if explicit := os.Getenv("DISPLAY"); explicit != "" && explicit != session["DISPLAY"] {
		return
	}
	if explicit := os.Getenv("WAYLAND_DISPLAY"); explicit != "" && explicit != session["WAYLAND_DISPLAY"] {
		return
	}
	for name, value := range session {
		setMissing(name, value)
	}
}

func setMissing(name, value string) {
	if _, exists := os.LookupEnv(name); !exists {
		_ = os.Setenv(name, value)
	}
}

func ownedPath(path string, uid int, kind os.FileMode) bool {
	info, err := os.Lstat(path)
	if err != nil || info.Mode().Type() != kind {
		return false
	}
	if kind == os.ModeDir && info.Mode().Perm()&0077 != 0 {
		return false
	}
	return int(info.Sys().(*syscall.Stat_t).Uid) == uid
}

var localX = regexp.MustCompile(`^:[0-9]+([.][0-9]+)?$`)
var localWayland = regexp.MustCompile(`^wayland-[0-9]+$`)

func localDisplayVars(data, dir string, uid int) map[string]string {
	vars := map[string]string{}
	for line := range strings.Lines(data) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch key {
		case "DISPLAY":
			if localX.MatchString(value) {
				vars[key] = value
			}
		case "WAYLAND_DISPLAY":
			if localWayland.MatchString(value) && ownedPath(filepath.Join(dir, value), uid, os.ModeSocket) {
				vars[key] = value
			}
		case "XAUTHORITY":
			if filepath.Dir(value) == dir && ownedPath(value, uid, 0) {
				vars[key] = value
			}
		}
	}
	if vars["DISPLAY"] == "" {
		delete(vars, "XAUTHORITY")
	}
	return vars
}
