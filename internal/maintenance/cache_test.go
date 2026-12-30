package maintenance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCacheSummary(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", base)
	data := map[string]string{"paccache": "==> no candidate packages found for pruning"}
	s, called := mockSystem(t, data)
	plan, err := s.Clean(t.Context(), "summary", nil)
	if err != nil || plan.Cleanup.Total.Bytes != 0 || plan.Apply != nil {
		t.Fatal(plan, err)
	}
	if err = os.MkdirAll(filepath.Join(base, "yay", "a"), 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(base, "example package.pkg.tar.zst")
	for _, name := range []string{file, file + ".sig"} {
		if err = os.WriteFile(name, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// Два источника возвращают одинаковые пути. Подпись добавляет байты, но не пакет.
	data["paccache"] = "==> Candidate packages:\n" + file + "\x00" + file + ".sig\x00\n==> finished dry run"
	plan, err = s.Clean(t.Context(), "summary", nil)
	if err != nil || plan.Apply != nil || *called != "" || plan.Cleanup.Total != (CacheSize{Archives: 1, Bytes: 8}) || plan.Cleanup.Sources["yay"].Bytes != 0 {
		t.Fatal(plan, err)
	}
	for _, bad := range []string{"неверный ответ", "head\n/нет-файла\x00\nend", "head\nrelative\x00\nend"} {
		data["paccache"] = bad
		if _, err = s.Clean(t.Context(), "summary", nil); err == nil {
			t.Fatal("неполная оценка", bad)
		}
	}
}

func TestDeveloperWarnings(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("go.mod", nil, 0600); err != nil {
		t.Fatal(err)
	}
	s, called := mockSystem(t, map[string]string{"pacman": "go\ncmake\ngcc-libs\nother"})
	p, err := s.Clean(t.Context(), "orphans", nil)
	if err != nil || p.Apply != nil || len(p.Warnings) != 3 || !strings.Contains(p.Warnings["go"], "go.mod") || p.Details[0] != "go" || !strings.Contains(p.DisplayDetails()[0], "⚠") {
		t.Fatal(p, err)
	}
	p, err = s.Clean(t.Context(), "orphans", []string{"cmake"})
	if err != nil || *called != "" || len(p.Warnings) != 1 || p.Warnings["cmake"] == "" || p.Command[len(p.Command)-1] != "cmake" {
		t.Fatal(p, err)
	}
}
