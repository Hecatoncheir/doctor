package repository

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/wasm"
)

func TestTrustedGitAndPin(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("нет Git")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
	config, err := os.UserConfigDir()
	if err != nil || !strings.HasPrefix(config, dir) {
		t.Fatal(err, config)
	}
	repo := t.TempDir()
	url := "file://" + repo
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	commit := func() {
		git("add", ".")
		git("-c", "user.name=Doctor", "-c", "user.email=test@example.invalid", "commit", "-m", "fixture")
	}
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded := hex.EncodeToString(pub)
	configure := func(name string) {
		raw, err := json.Marshal(publishers{Required: true, Keys: map[string]string{name: encoded}})
		if err != nil {
			t.Fatal(err)
		}
		write(filepath.Join(config, "doctor", "publishers.json"), raw)
	}
	git("init", "--template=")
	image, err := os.ReadFile("../../builtin/storage-space.wasm")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(repo, "check.wasm")
	write(file, image)
	commit()
	engine, err := wasm.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close(t.Context())
	c := &catalog.Catalog{Engine: engine}
	fetch := func(raw string) ([]File, error) { return Fetch(t.Context(), raw, c) }
	for _, invalid := range []string{"null", "{}", `{"require":true,"keys":{}}`, `{"keys":{}}{}`} {
		write(filepath.Join(config, "doctor", "publishers.json"), []byte(invalid))
		if _, err := trustedKey(url); err == nil {
			t.Errorf("принята неверная конфигурация %s", invalid)
		}
	}
	configure(url)
	if _, err := fetch(url); err == nil {
		t.Fatal("принят неподписанный модуль")
	}
	write(file+".sig", ed25519.Sign(key, image))
	commit()
	pin := git("rev-parse", "HEAD")
	write(file+".sig", make([]byte, 64))
	commit()
	if _, err := fetch(url); err == nil {
		t.Fatal("принята неверная подпись")
	}
	files, err := fetch(url + "#" + pin)
	if err != nil || len(files) != 1 || files[0].Revision != pin || files[0].Publisher != encoded {
		t.Fatal(err)
	}
	dest := t.TempDir()
	if err := Save(dest, files); err != nil {
		t.Fatal(err)
	}
	c.Directory(t.Context(), dest)
	updates, notes, err := Updates(t.Context(), dest, c, "")
	if err != nil || len(updates) != 0 || len(notes) != 1 || !strings.Contains(notes[0], pin) {
		t.Fatal(updates, notes, err)
	}
	configure("other")
	if err := Save(t.TempDir(), files); err == nil {
		t.Fatal("издатель больше не доверенный")
	}
	if _, err := fetch(url + "#" + pin); err == nil {
		t.Fatal("неизвестный издатель")
	}
	for _, bad := range []string{"#main", "#--all", "#" + pin + "#xx", "#"} {
		if Validate(url+bad) == nil {
			t.Fatal(bad)
		}
	}
}
