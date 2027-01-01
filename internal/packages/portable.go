package packages

import (
	"context"
	"fmt"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type Backend struct {
	Name          string
	Find, Install []string
}

func For(distro string) Backend {
	switch distro {
	case "debian", "ubuntu":
		return Backend{"apt", []string{"apt-cache", "show", "--"}, []string{"sudo", "apt-get", "install", "--"}}
	case "fedora":
		return Backend{"dnf", []string{"dnf", "info", "--available", "--"}, []string{"sudo", "dnf", "install", "--"}}
	case "darwin":
		return Backend{"brew", []string{"brew", "info", "--formula"}, []string{"brew", "install", "--formula"}}
	case "windows":
		return Backend{"winget", []string{"winget", "show", "--source", "winget", "--disable-interactivity", "--exact", "--id"}, []string{"winget", "install", "--source", "winget", "--exact", "--id"}}
	}
	return Backend{}
}

func (m Manager) portableFind(ctx context.Context, t p.Tool) (Candidate, error) {
	b := For(m.Distro)
	if b.Name == "" || !m.Available(b.Find[0]) || !m.Available(b.Install[0]) {
		return Candidate{}, fmt.Errorf("менеджер пакетов недоступен для %q", m.Distro)
	}
	name := t.Packages[m.Distro]
	if name == "" {
		name = t.Binary
	}
	if m.Distro == "windows" && t.Packages[m.Distro] == "" {
		switch t.Binary {
		case "git":
			name = "Git.Git"
		case "sqlite3":
			name = "SQLite.SQLite"
		}
	}
	if m.Distro == "darwin" && name == "sqlite3" {
		name = "sqlite"
	}
	if !valid.MatchString(name) {
		return Candidate{}, fmt.Errorf("неверное имя пакета")
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if err := m.Run(ctx, false, b.Find[0], append(b.Find[1:], name)...); err != nil {
		return Candidate{}, fmt.Errorf("%s · %s: %w", b.Name, name, err)
	}
	return Candidate{t.Binary, name, b.Name}, nil
}

func (m Manager) Command(c Candidate) ([]string, error) {
	if !valid.MatchString(c.Package) || !valid.MatchString(c.Binary) {
		return nil, fmt.Errorf("недопустимое имя пакета или программы")
	}
	if m.Distro == "arch" {
		switch c.Manager {
		case "pacman":
			return []string{"sudo", "pacman", "-S", "--needed", "--", c.Package}, nil
		case "yay":
			return []string{"yay", "-S", "--aur", "--needed", "--", c.Package}, nil
		}
	}
	if b := For(m.Distro); b.Name != "" && c.Manager == b.Name {
		return append(b.Install, c.Package), nil
	}
	return nil, fmt.Errorf("неизвестный менеджер пакетов для %q", m.Distro)
}
