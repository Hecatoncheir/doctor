package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/host"
	"github.com/Hecatoncheir/doctor/internal/packages"
	"github.com/Hecatoncheir/doctor/internal/repository"
	"github.com/Hecatoncheir/doctor/internal/wasm"
)

func newTestApp(t *testing.T) *app.App {
	ctx := t.Context()
	e, err := wasm.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Close(context.Background()) })
	dir := t.TempDir()
	return &app.App{Catalog: &catalog.Catalog{Engine: e}, System: host.Detect(), Manager: packages.New("arch"), Directory: filepath.Join(dir, "checks"), Config: filepath.Join(dir, "config.json")}
}

func buildExample(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name+".wasm")
	cmd := exec.Command("go", "build", "-o", path, "./examples/"+name)
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	return path
}

func TestDropIn(t *testing.T) {
	a := newTestApp(t)
	ctx := t.Context()
	dir := filepath.Join(a.Directory, "storage")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	buildExample(t, dir, "sdk")
	buildExample(t, a.Directory, "hello")
	if err := os.WriteFile(filepath.Join(dir, "malformed.wasm"), []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	a.Catalog.Directory(ctx, a.Directory)
	r := a.Run(ctx, "")
	if len(r.Results) != 2 || len(r.Errors) != 1 || r.Code() != 2 {
		t.Fatal(r)
	}
	if r.Results[0].Status != "INFO" || r.Results[1].ID != "storage.reserve" || r.Results[1].Status == "ERROR" {
		t.Fatal(r)
	}
	if err := a.Save(app.Settings{Selected: map[string]bool{"storage.reserve": false}}); err != nil {
		t.Fatal(err)
	}
	a.Settings = app.Settings{}
	if err := a.Read(); err != nil {
		t.Fatal(err)
	}
	if len(a.Run(ctx, "").Results) != 1 || len(a.Run(ctx, "storage").Results) != 1 {
		t.Fatal("не применились настройки или фильтр")
	}
}

func TestGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("нет Git")
	}
	a := newTestApp(t)
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	git("init", "--template=")
	buildExample(t, repo, "hello")
	git("add", "hello.wasm")
	git("-c", "user.name=Doctor", "-c", "user.email=test@example.invalid", "commit", "-m", "example")
	files, err := repository.Fetch(t.Context(), "file://"+repo, a.Catalog)
	if err != nil || len(files) != 1 {
		t.Fatalf("загрузка: %v", err)
	}
	if err := repository.Save(a.Directory, files); err != nil {
		t.Fatal(err)
	}
	if err := repository.Save(a.Directory, files); err == nil {
		t.Fatal("разрешена перезапись")
	}
	if err := os.Remove(filepath.Join(a.Directory, "example", "example.hello.wasm.doctor.json")); err != nil {
		t.Fatal(err)
	}
	if err := repository.Track(a.Directory, files[0], true); err != nil {
		t.Fatal(err)
	}
	if err := repository.Track(a.Directory, files[0], true); err == nil {
		t.Fatal("перезапись источника")
	}
	a.Catalog.Directory(t.Context(), a.Directory)
	if r := a.Run(t.Context(), ""); len(r.Results) != 1 || r.Results[0].ID != "example.hello" || r.Code() != 0 {
		t.Fatal(r)
	}
	if _, err := repository.Fetch(t.Context(), "file://"+repo, a.Catalog); err == nil {
		t.Fatal("пропущен конфликт ID")
	}
	// Заменяем строку в секции данных, не меняя длину WASM.
	path := filepath.Join(repo, "hello.wasm")
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	next := bytes.Replace(blob, []byte(`"version":"1.0.0"`), []byte(`"version":"1.1.0"`), 1)
	if bytes.Equal(blob, next) {
		t.Fatal("версия не найдена")
	}
	if err = os.WriteFile(path, next, 0600); err != nil {
		t.Fatal(err)
	}
	git("-c", "user.name=Doctor", "-c", "user.email=test@example.invalid", "commit", "-am", "update")
	updates, _, err := repository.Updates(t.Context(), a.Directory, a.Catalog, "")
	if err != nil || len(updates) != 1 || updates[0].Next.Version != "1.1.0" {
		t.Fatal(len(updates), err)
	}
	local := filepath.Join(a.Directory, "example", "example.hello.wasm")
	if err = os.WriteFile(local, []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	if updates[0].Apply(a.Directory) == nil {
		t.Fatal("затёрты изменения")
	}
	if err = os.WriteFile(local, blob, 0600); err != nil {
		t.Fatal(err)
	}
	if err = updates[0].Apply(a.Directory); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string][]byte{local: next, local + ".bak": blob} {
		if data, err := os.ReadFile(f); err != nil || !bytes.Equal(data, want) {
			t.Fatal(f, err)
		}
	}
	if updates[0].Apply(a.Directory) == nil {
		t.Fatal("план применён повторно")
	}
	rq := request{Action: "rollback", Target: "modules", Names: []string{"example.hello"}}
	rollback, err := prepare(t.Context(), a, rq)
	if err != nil || rollback.Apply == nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(local+".bak", []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if rollback.Apply(t.Context()) == nil {
		t.Fatal("заменена повреждённая копия")
	}
	if err = os.WriteFile(local+".bak", blob, 0600); err != nil {
		t.Fatal(err)
	}
	if err = rollback.Apply(t.Context()); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string][]byte{local: blob, local + ".bak": next} {
		if data, err := os.ReadFile(f); err != nil || !bytes.Equal(data, want) {
			t.Fatal(f, err)
		}
	}
	if rollback.Apply(t.Context()) == nil {
		t.Fatal("повторный откат по старому плану")
	}
}

func TestRecommendation(t *testing.T) {
	a := newTestApp(t)
	a.System = host.System{OS: "linux", Distro: "arch", NVMe: true}
	a.Scan(t.Context(), bundled, "", true)
	if len(a.Entries) == 0 {
		t.Skip("минимальная сборка")
	}
	a.Manager.Available = func(string) bool { return false }
	r := a.Run(t.Context(), "storage.nvme")
	if len(r.Results) != 1 || r.Results[0].Status != "SKIP" || len(r.Recommendations) != 1 || r.Recommendations[0].Packages["arch"] != "nvme-cli" {
		t.Fatal(r)
	}
	a.System.SATA = true
	r = a.Run(t.Context(), "storage.smart")
	if len(r.Recommendations) != 1 || r.Recommendations[0].Packages["arch"] != "smartmontools" {
		t.Fatal(r)
	}
	a.System.SATA = false
	if len(a.Run(t.Context(), "storage.smart").Recommendations) != 0 {
		t.Fatal("предложен smartctl без SATA")
	}
	a.System.NVMe = false
	if len(a.Run(t.Context(), "storage.nvme").Recommendations) != 0 {
		t.Fatal("предложен инструмент без устройства")
	}
}

func TestLanguageAndSettings(t *testing.T) {
	a := newTestApp(t)
	if err := os.MkdirAll(a.Directory, 0700); err != nil {
		t.Fatal(err)
	}
	buildExample(t, a.Directory, "sdk")
	a.Catalog.Directory(t.Context(), a.Directory)
	if err := a.Read(); err != nil {
		t.Fatal(err)
	}
	apply := func(target string, names ...string) {
		t.Helper()
		p, err := settingsPlan(a, request{Target: target, Names: names})
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Apply(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	apply("all")
	apply("theme", "gruvbox")
	apply("language", "en")
	if !a.Settings.All {
		t.Fatal(a.Settings)
	}
	r := a.Run(t.Context(), "")
	if len(r.Results) != 1 || r.Results[0].Name != "Build reserve" || !strings.Contains(r.Results[0].Message, "build") {
		t.Fatal(r)
	}
	apply("custom", "storage.reserve")
	a.Settings = app.Settings{}
	if err := a.Read(); err != nil {
		t.Fatal(err)
	}
	if a.Settings.Theme != "gruvbox" || a.Settings.Language != "en" || !a.Settings.Selected["storage.reserve"] {
		t.Fatal(a.Settings)
	}
	for _, id := range []string{"", "../ru", "absent"} {
		if _, err := settingsPlan(a, request{Target: "language", Names: []string{id}}); err == nil {
			t.Fatal(id)
		}
	}
	dir := filepath.Join(filepath.Dir(a.Config), "languages")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "demo.json"), []byte(`{"id":"demo","name":"Demo","messages":{"theme":"Test"},"modules":{"storage.reserve":{"name":"Custom","ok":"Override","low":"Override"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	a.ReloadStyle()
	apply("language", "demo")
	r = a.Run(t.Context(), "")
	if len(r.Results) != 1 || r.Results[0].Name != "Custom" || r.Results[0].Message != "Override" {
		t.Fatal(r)
	}
}
