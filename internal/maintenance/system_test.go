package maintenance

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/packages"
)

func mockSystem(t *testing.T, outputs map[string]string) (System, *string) {
	t.Helper()
	var called string
	m := packages.Manager{Distro: "arch", Available: func(s string) bool { return s != "yay" || outputs["yay"] != "" }}
	m.Run = func(_ context.Context, interactive bool, name string, args ...string) error {
		if !interactive {
			t.Fatal("нет диалога")
		}
		called = name + " " + strings.Join(args, " ")
		return nil
	}
	return System{Manager: m, Read: func(_ context.Context, name string, args ...string) (string, error) {
		if name == "pacman" && args[0] == "-Q" {
			return args[1] + " 1", nil
		}
		if out, ok := outputs[name]; ok {
			return out, nil
		}
		return "", fmt.Errorf("неожиданный вызов %s", name)
	}}, &called
}

func TestFullUpdate(t *testing.T) {
	for _, test := range []struct{ aur, cmd string }{{"yay 1 -> 2", "yay -Syu"}, {"", "sudo pacman -Syu"}} {
		s, called := mockSystem(t, map[string]string{"checkupdates": "pacman 1 -> 2\nlib 1 -> 2", "yay": test.aur})
		p, err := s.Upgrade(t.Context(), "managers")
		if err != nil || p.Apply == nil || *called != "" || !strings.Contains(p.Details[0], "pacman 1 -> 2") {
			t.Fatal(p, err)
		}
		if err := p.Apply(t.Context()); err != nil || *called != test.cmd {
			t.Fatal(*called, err)
		}
	}
}

func TestNoImplicitCleanup(t *testing.T) {
	file := filepath.Join(t.TempDir(), "cache-v1")
	if err := os.WriteFile(file, []byte("pkg"), 0600); err != nil {
		t.Fatal(err)
	}
	data := map[string]string{"pacman": "go\ncmake", "paccache": "head\n" + file + "\x00\nend"}
	s, called := mockSystem(t, data)
	p, err := s.Clean(t.Context(), "orphans", nil)
	if err != nil || p.Apply != nil || len(p.Details) != 2 {
		t.Fatal(p, err)
	}
	for _, name := range []string{"explicit", "--help", "../go"} {
		if _, err := s.Clean(t.Context(), "orphans", []string{name}); err == nil {
			t.Fatal(name)
		}
	}
	p, err = s.Clean(t.Context(), "orphans", []string{"cmake"})
	if err != nil {
		t.Fatal(err)
	}
	data["pacman"] = "go"
	if p.Apply(t.Context()) == nil {
		t.Fatal("изменился список")
	}
	p, err = s.Clean(t.Context(), "cache", nil)
	if err != nil {
		t.Fatal(err)
	}
	data["paccache"] += "other"
	if p.Apply(t.Context()) == nil || *called != "" {
		t.Fatal("устаревший план")
	}
	p, err = s.Clean(t.Context(), "cache", nil)
	if err != nil || p.Apply(t.Context()) != nil || *called != "sudo paccache -r -k 1 --nocolor" {
		t.Fatal(*called, err)
	}
}
func TestFlatpak(t *testing.T) {
	s, called := mockSystem(t, map[string]string{"flatpak": "org.test.App", "python3": "runtime/org.test.Old/x86_64/1"})
	p, err := s.Upgrade(t.Context(), "flatpak")
	if err != nil || p.Apply(t.Context()) != nil || *called != "flatpak update --user" {
		t.Fatal(*called, err)
	}
	p, err = s.Clean(t.Context(), "flatpak-system", nil)
	if err != nil || p.Apply(t.Context()) != nil || *called != "flatpak uninstall --system --unused" {
		t.Fatal(*called, err)
	}
}

func TestVerifyTransaction(t *testing.T) {
	data := map[string]string{"flatpak": "org.test.App"}
	s, called := mockSystem(t, data)
	ctx := t.Context()
	p, err := s.Upgrade(ctx, "flatpak")
	if err != nil {
		t.Fatal(err)
	}
	p = s.Checked(p, "flatpak", true)
	data["flatpak"] = "org.changed"
	if p.Apply(ctx) == nil || *called != "" {
		t.Fatal("устаревший план")
	}
	data["flatpak"] = "org.test.App"
	if p.Apply(ctx) == nil || *called == "" {
		t.Fatal("успешный код возврата без изменений")
	}
	s.Run = func(context.Context, bool, string, ...string) error { data["flatpak"] = ""; return nil }
	p, err = s.Upgrade(ctx, "flatpak")
	if err != nil || s.Checked(p, "flatpak", true).Apply(ctx) != nil {
		t.Fatal(err)
	}
}
