package packages

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type Candidate struct {
	Binary, Package, Manager string
}

type Manager struct {
	Distro    string
	Available func(string) bool
	Run       func(ctx context.Context, interactive bool, program string, args ...string) error
}

func New(distro string) Manager {
	return Manager{Distro: distro, Available: func(name string) bool { _, err := exec.LookPath(name); return err == nil }, Run: command}
}

func command(ctx context.Context, interactive bool, program string, args ...string) error {
	cmd := exec.CommandContext(ctx, program, args...)
	if interactive {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	return cmd.Run()
}

var valid = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+@-]{0,95}$`)

func (m Manager) Find(ctx context.Context, t p.Tool) (Candidate, error) {
	if m.Distro != "arch" || !m.Available("pacman") {
		return Candidate{}, fmt.Errorf("установка реализована только для Arch Linux с pacman")
	}
	name := t.Packages["arch"]
	if name == "" {
		name = t.Binary
	}
	if !valid.MatchString(name) {
		return Candidate{}, fmt.Errorf("неверное имя пакета")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if m.Run(ctx, false, "pacman", "-Si", "--", name) == nil {
		return Candidate{t.Binary, name, "pacman"}, nil
	}
	if m.Available("yay") && m.Run(ctx, false, "yay", "-Si", "--aur", "--", name) == nil {
		return Candidate{t.Binary, name, "yay"}, nil
	}
	if ctx.Err() != nil {
		return Candidate{}, ctx.Err()
	}
	return Candidate{}, fmt.Errorf("пакет %s не найден в доступных источниках или поиск завершился ошибкой", name)
}

func (m Manager) Install(ctx context.Context, c Candidate) error {
	if !valid.MatchString(c.Package) || m.Distro != "arch" {
		return fmt.Errorf("недопустимый пакет или платформа")
	}
	var err error
	switch c.Manager {
	case "pacman":
		err = m.Run(ctx, true, "sudo", "pacman", "-S", "--needed", "--", c.Package)
	case "yay":
		err = m.Run(ctx, true, "yay", "-S", "--aur", "--needed", "--", c.Package)
	default:
		return fmt.Errorf("неизвестный менеджер пакетов")
	}
	if err != nil {
		return err
	}
	if !m.Available(c.Binary) {
		return fmt.Errorf("после установки программа %s не найдена в PATH", c.Binary)
	}
	return nil
}
