package pacnew

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}
func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func pair(t *testing.T) (string, *Review) {
	t.Helper()
	dir := t.TempDir()
	put(t, dir, "app.conf", "key=OLD\nkeep=yes\nend=local")
	put(t, dir, "app.conf.pacnew", "key=NEW\nkeep=yes\nend=vendor\n")
	r, err := Open(dir, "merge", "app.conf")
	if err != nil || len(r.Hunks) != 2 {
		t.Fatal(err, r)
	}
	return dir, r
}

func TestMergeRollback(t *testing.T) {
	dir, r := pair(t)
	old := read(t, dir, r.Path)
	for _, ids := range [][]string{{"0"}, {"1", "1"}, {"3"}, {"-1"}} {
		if _, err := r.Select(ids); err == nil {
			t.Fatal(ids)
		}
	}
	chosen, err := r.Select([]string{"2"})
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Apply(t.Context(), dir, chosen); err != nil {
		t.Fatal(err)
	}
	merged := read(t, dir, r.Path)
	if merged != "key=OLD\nkeep=yes\nend=vendor\n" || read(t, dir, r.Backup) != old {
		t.Fatal("слияние")
	}
	if err = r.Apply(t.Context(), dir, chosen); !errors.Is(err, changed) {
		t.Fatal(err)
	}
	rollback, err := Open(dir, "rollback", r.Backup)
	if err != nil {
		t.Fatal(err)
	}
	if err = rollback.Apply(t.Context(), dir, nil); err != nil {
		t.Fatal(err)
	}
	if read(t, dir, r.Path) != old || read(t, dir, rollback.Backup) != merged {
		t.Fatal("откат")
	}
	for _, name := range []string{r.Path, r.Backup, rollback.Backup} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil || st.Mode().Perm() != 0600 {
			t.Fatal(err, st)
		}
	}
}

func TestLocale(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "locale.gen", "# old\nru_RU.UTF-8 UTF-8\nen_US.UTF-8 UTF-8\n")
	put(t, dir, "locale.gen.pacnew", "# new\n#ru_RU.UTF-8 UTF-8\n#de_DE.UTF-8 UTF-8\n")
	r, err := Open(dir, "merge", "locale.gen")
	if err != nil {
		t.Fatal(err)
	}
	all := map[int]bool{}
	for i := range r.Hunks {
		all[i+1] = true
	}
	if err = r.Apply(t.Context(), dir, all); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, r.Path); got != "# new\nru_RU.UTF-8 UTF-8\n#de_DE.UTF-8 UTF-8\nen_US.UTF-8 UTF-8\n" {
		t.Fatal(got)
	}
}

func TestRejectStale(t *testing.T) {
	for _, test := range []string{"original", "source", "symlink", "mode", "backup", "cancel", "empty", "denied"} {
		t.Run(test, func(t *testing.T) {
			dir, r := pair(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			chosen := map[int]bool{1: true}
			file := filepath.Join(dir, r.Path)
			switch test {
			case "original":
				put(t, dir, r.Path, "concurrent")
			case "source":
				put(t, dir, r.Path+".pacnew", "concurrent")
			case "symlink":
				if err := os.Remove(file + ".pacnew"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(file, file+".pacnew"); err != nil {
					t.Fatal(err)
				}
			case "mode":
				if err := os.Chmod(file, 0640); err != nil {
					t.Fatal(err)
				}
			case "backup":
				put(t, dir, r.Backup, "existing")
			case "cancel":
				cancel()
			case "empty":
				chosen = nil
			case "denied":
				if os.Geteuid() == 0 {
					t.Skip("root")
				}
				if err := os.Chmod(dir, 0500); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(dir, 0700)
			}
			old := read(t, dir, r.Path)
			if err := r.Apply(ctx, dir, chosen); err == nil || read(t, dir, r.Path) != old {
				t.Fatal("небезопасная запись", err)
			}
			if test == "backup" && read(t, dir, r.Backup) != "existing" {
				t.Fatal("заменена копия")
			}
		})
	}
}

func TestRejectUnsafe(t *testing.T) {
	dir, r := pair(t)
	for _, value := range []string{"a\x00b", "\xff", strings.Repeat("x", limit+1)} {
		put(t, dir, r.Path+".pacnew", value)
		if _, err := Open(dir, "merge", r.Path); err == nil {
			t.Fatal("небезопасный ввод")
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	put(t, dir, r.Path+".pacnew", "vendor")
	for _, name := range []string{"/etc/app.conf", "../app.conf", "alias/app.conf", "./app.conf", "app.conf.pacnew"} {
		if _, err := Open(dir, "merge", name); err == nil {
			t.Fatal(name)
		}
	}
	if err := os.Link(filepath.Join(dir, r.Path), filepath.Join(dir, "alias2")); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, "merge", r.Path); err == nil {
		t.Fatal("жёсткая ссылка")
	}
}

func TestPrivateSource(t *testing.T) {
	dir, r := pair(t)
	if err := os.Chmod(filepath.Join(dir, r.Path), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, "merge", r.Path); err == nil {
		t.Fatal("закрытый шаблон в открытом файле")
	}
}

func TestDiffRoundTrip(t *testing.T) {
	for _, a := range []string{"", "a", "a\nb\n", "a\na\nb\n", "a\na\nb\nc\n"} {
		for _, b := range []string{"", "a\n", "a\nb\n", "b\nb\na\n", "x\na\ny\nb\nc\nz"} {
			old, next := strings.SplitAfter(a, "\n"), strings.SplitAfter(b, "\n")
			hunks, err := diff(old, next)
			if err != nil {
				t.Fatal(err)
			}
			all := map[int]bool{}
			for i := range hunks {
				all[i+1] = true
			}
			if combine(old, hunks, nil) != a || combine(old, hunks, all) != b {
				t.Fatal(a, b, hunks)
			}
		}
	}
}
