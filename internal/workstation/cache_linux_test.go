package workstation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, root, path, content string) string {
	t.Helper()
	full := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-40 * 24 * time.Hour)
	if err := os.Chtimes(full, old, old); err != nil {
		t.Fatal(err)
	}
	return full
}

func TestCleanup(t *testing.T) {
	home := t.TempDir()
	ctx := t.Context()
	file := func(n string) string { return ".cache/go-build/aa/" + strings.Repeat(n, 64) + "-d" }
	goCache := put(t, home, file("a"), "binary")
	source := put(t, home, "src/main.go", "code")
	save := put(t, home, ".local/share/Steam/steamapps/shadercache/10/save.dat", "progress")
	shader := put(t, home, ".local/share/Steam/steamapps/shadercache/10/fozpipelinesv6/app.foz", "shader")
	recent := put(t, home, file("b"), "new")
	if err := os.Chtimes(recent, time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(source, filepath.Join(home, file("c"))); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(source, filepath.Join(home, file("d"))); err != nil {
		t.Fatal(err)
	}
	if _, err := cleanup(ctx, home, "dev", []string{"../../src"}); err == nil {
		t.Fatal("неизвестный объект")
	}
	preview, err := cleanup(ctx, home, "dev", nil)
	if err != nil || preview.Apply != nil || len(preview.Details) != 2 || len(preview.Files) != 1 {
		t.Fatal(err, preview)
	}
	apply := func(group, id string) Cleanup {
		plan, err := cleanup(ctx, home, group, []string{id})
		if err != nil || plan.Apply == nil {
			t.Fatal(err, plan)
		}
		return plan
	}
	stale := apply("dev", "go")
	put(t, home, file("a"), "changed")
	if stale.Apply(ctx) == nil {
		t.Fatal("устаревший план")
	}
	if err = apply("dev", "go").Apply(ctx); err != nil {
		t.Fatal(err)
	}
	if exists(goCache) || !exists(shader) {
		t.Fatal("неверный набор файлов")
	}
	if err = apply("shaders", "steam").Apply(ctx); err != nil {
		t.Fatal(err)
	}
	if exists(shader) {
		t.Fatal(shader)
	}
	for _, f := range []string{save, recent, source, filepath.Join(home, file("c")), filepath.Join(home, file("d"))} {
		if !exists(f) {
			t.Fatal(f)
		}
	}
}

func TestModelLinks(t *testing.T) {
	home := t.TempDir()
	content := strings.Repeat("x", 1<<20)
	src := put(t, home, ".cache/torch/a", content)
	put(t, home, ".cache/huggingface/hub/b", content)
	if err := os.Link(src, filepath.Join(home, ".cache/torch/c")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	data, err := Read(t.Context(), "ai.duplicates")
	if err != nil || data.Values["duplicates"] != 1 || data.Values["total.bytes"] != 2<<20 || !exists(src) {
		t.Fatal(data, err)
	}
}

func TestSteam(t *testing.T) {
	home := t.TempDir()
	base := ".local/share/Steam/"
	put(t, home, base+"steamapps/appmanifest_1.acf", `"name" "Proton 9.0"`)
	put(t, home, base+"config/config.vdf", `"name" "proton_9.0"`)
	d := newData()
	d.steam(home)
	if d.Values["proton"] != 1 || d.Values["proton.unmapped"] != 0 {
		t.Fatal(d)
	}
}

func TestProtection(t *testing.T) {
	home := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(home, ".cache")); err != nil {
		t.Fatal(err)
	}
	if _, err := cleanup(t.Context(), home, "dev", []string{"go"}); err == nil {
		t.Fatal("символическая ссылка")
	}
}
