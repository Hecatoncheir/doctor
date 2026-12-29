package packages

import (
	"context"
	"fmt"
	"slices"
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestManagers(t *testing.T) {
	for _, source := range []string{"pacman", "yay", "none"} {
		t.Run(source, func(t *testing.T) {
			installed := false
			m := Manager{Distro: "arch", Available: func(bin string) bool {
				if bin == "nvme" {
					return installed
				}
				return bin == "pacman" || bin == "yay" && source != "none"
			}}
			m.Run = func(_ context.Context, interactive bool, program string, args ...string) error {
				if args[len(args)-1] != "nvme-cli" {
					t.Fatal(args)
				}
				if !interactive {
					if program != source {
						return fmt.Errorf("не найдено")
					}
					return nil
				}
				if source == "pacman" && program != "sudo" || source == "yay" && (program != "yay" || !slices.Contains(args, "--aur")) {
					t.Fatal(program, args)
				}
				if slices.Contains(args, "--noconfirm") {
					t.Fatal("отключено подтверждение")
				}
				installed = true
				return nil
			}
			c, err := m.Find(t.Context(), p.Tool{Binary: "nvme", Packages: map[string]string{"arch": "nvme-cli"}})
			if source == "none" {
				if err == nil {
					t.Fatal("ожидалась ошибка")
				}
				return
			}
			if err != nil || c.Manager != source || installed {
				t.Fatal(c, err)
			}
			if err := m.Install(t.Context(), c); err != nil || !installed {
				t.Fatal(err)
			}
		})
	}
}
