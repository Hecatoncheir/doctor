package packages

import (
	"context"
	"slices"
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestPortableInstall(t *testing.T) {
	for distro, manager := range map[string]string{"windows": "winget", "darwin": "brew", "debian": "apt", "fedora": "dnf"} {
		m := New(distro)
		m.Available = func(string) bool { return true }
		var calls []bool
		m.Run = func(_ context.Context, interactive bool, program string, args ...string) error {
			if slices.Contains(args, "--yes") || slices.Contains(args, "-y") {
				t.Fatal(args)
			}
			calls = append(calls, interactive)
			return nil
		}
		ctx := t.Context()
		if _, err := m.Find(ctx, p.Tool{Binary: "--bad"}); err == nil {
			t.Fatal("опция вместо пакета")
		}
		c, err := m.Find(ctx, p.Tool{Binary: "git"})
		if err != nil || c.Manager != manager {
			t.Fatal(c, err)
		}
		if distro == "windows" && c.Package != "Git.Git" {
			t.Fatal(c)
		}
		if err = m.Install(ctx, c); err != nil || !slices.Equal(calls, []bool{false, true}) {
			t.Fatal(calls, err)
		}
	}
}
