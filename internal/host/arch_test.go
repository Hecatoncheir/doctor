package host

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Hecatoncheir/doctor/internal/maintenance"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestArchLocalSources(t *testing.T) {
	dir := t.TempDir()
	write := func(file, data string) {
		t.Helper()
		path := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, release := dir+"/modules", dir+"/release"
	if _, err := archKernel(release, root); err == nil {
		t.Fatal("нет ядра")
	}
	write("release", "1.2.3\n")
	write("modules/1.2.4/modules.dep", "")
	write("modules/1.2.4/pkgbase", "linux")
	k, err := archKernel(release, root)
	if err != nil || k.Running != "1.2.3" || len(k.Installed) != 1 || k.Installed[0] != "1.2.4" {
		t.Fatal(k, err)
	}
	if _, err = initImages(root, dir); err == nil {
		t.Fatal("для нетипового /boot нет данных")
	}
	write("vmlinuz-linux", "kernel")
	v, err := initImages(root, dir)
	if err != nil || len(v) != 1 || v[0].Image {
		t.Fatal(v, err)
	}
	write("initramfs-linux.img", "image")
	v, err = initImages(root, dir)
	if err != nil || len(v) != 1 || !v[0].Image {
		t.Fatal(v, err)
	}
	write("private/test.pacsave", "secret")
	write("conf.pacnew", "secret")
	files, err := configRemnants(t.Context(), dir)
	if err != nil || files.Total != 2 || strings.Contains(strings.Join(files.Items, " "), "private") {
		t.Fatal(files, err)
	}
	if _, err = keyringVersion("bad", time.Now()); err == nil {
		t.Fatal("нет версии")
	}
	key, err := keyringVersion("archlinux-keyring 20261204-1", time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || key.Age != 28 {
		t.Fatal(key, err)
	}
}

func TestArchQueries(t *testing.T) {
	for id, expected := range map[string]string{
		"arch.dkms": "dkms status", "arch.aur": "yay -Qua --color never", "arch.foreign": "pacman -Qm", "arch.ignored": "pacman-conf IgnorePkg IgnoreGroup", "arch.rebuild": "checkrebuild", "arch.updates": "checkupdates --nocolor",
	} {
		s := maintenance.System{Read: func(_ context.Context, name string, args ...string) (string, error) {
			if strings.TrimSpace(name+" "+strings.Join(args, " ")) != expected {
				t.Fatal(id, name, args)
			}
			return "a\t1\nb 2\n", nil
		}}
		got, err := packageList(t.Context(), s, id)
		if err != nil || got.Total != 2 || got.Items[0] != "a 1" {
			t.Fatal(id, err, got)
		}
		s.Read = func(context.Context, string, ...string) (string, error) { return "", errors.New("secret") }
		if _, err = packageList(t.Context(), s, id); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal(id, err)
		}
	}
}

func TestArchPolicies(t *testing.T) {
	for _, name := range []string{"arch.mirrors", "arch.aur", "arch.updates", "arch.integrity", "arch.rebuild"} {
		if ValidateSource(p.Manifest{}, name) == nil {
			t.Fatal(name)
		}
		if err := ValidateSource(p.Manifest{Execution: &p.Execution{Cost: "heavy", Network: true}}, name); err != nil {
			t.Fatal(name, err)
		}
	}
	servers := []string{"https://bad.example/core/os/x86_64", "https://mirror.example/arch/core/os/x86_64"}
	raw := `{"urls":[{"url":"https://mirror.example/arch/","active":true,"delay":10,"completion_pct":1}]}`
	got, err := mirrorStats(servers, strings.NewReader(raw))
	if err != nil || len(got) != 1 || got[0].Position != 2 || *got[0].Delay != 10 {
		t.Fatal(got, err)
	}
	if _, err = mirrorStats(servers[:1], strings.NewReader(raw)); err == nil {
		t.Fatal("неизвестное зеркало")
	}
	if _, err = mirrorStats(servers, strings.NewReader("")); err == nil {
		t.Fatal("нет ответа")
	}
}
