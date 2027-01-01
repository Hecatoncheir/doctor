package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalDisplayVars(t *testing.T) {
	dir := t.TempDir()
	socket, err := net.Listen("unix", filepath.Join(dir, "wayland-0"))
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	auth := filepath.Join(dir, ".mutter-Xwaylandauth")
	if err := os.WriteFile(auth, nil, 0600); err != nil {
		t.Fatal(err)
	}
	raw := "DISPLAY=:1.0\nWAYLAND_DISPLAY=wayland-0\nXAUTHORITY=" + auth + "\nAPI_TOKEN=private\nLD_PRELOAD=private\n"
	vars := localDisplayVars(raw, dir, os.Getuid())
	if len(vars) != 3 || vars["DISPLAY"] != ":1.0" || vars["XAUTHORITY"] != auth || vars["WAYLAND_DISPLAY"] != "wayland-0" {
		t.Fatal(vars)
	}
	if len(localDisplayVars("DISPLAY=remote:1\nXAUTHORITY=/tmp/untrusted\nWAYLAND_DISPLAY=../wayland-0", dir, os.Getuid())) != 0 {
		t.Fatal("принят удалённый или внешний сеанс")
	}
	if len(localDisplayVars("WAYLAND_DISPLAY=wayland-0", dir, os.Getuid()+1)) != 0 {
		t.Fatal("принят сокет другого пользователя")
	}
	if len(localDisplayVars("", dir, os.Getuid())) != 0 {
		t.Fatal("неожиданный дисплей")
	}
	t.Setenv("DISPLAY", ":7")
	setMissing("DISPLAY", ":0")
	if os.Getenv("DISPLAY") != ":7" {
		t.Fatal("переопределён дисплей")
	}
}
