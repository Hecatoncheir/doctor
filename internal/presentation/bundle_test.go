package presentation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	write := func(path, text string) {
		path = filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("themes/night.json", `{"id":"night","name":"Ночь","colors":{"accent":"#ff1111"}}`)
	write("languages/demo.json", `{"id":"en-GB","name":"Demo","messages":{"checks":"Tests"},"modules":{"one.demo":{"name":"My check"}}}`)
	b := Load(dir)
	if len(standard.Warnings) != 0 || len(b.Warnings) != 0 || len(b.Themes) != 3 || len(b.Languages) != 3 {
		t.Fatal(b.Warnings, standard.Warnings)
	}
	s := b.Resolve("night", "en-GB")
	if s.Colors["accent"] != "#ff1111" || s.Colors["text"] == "" || s.Text("checks") != "Tests" || s.Text("theme") != "Тема" {
		t.Fatal(s)
	}
	words := s.Module("one.demo", map[string]map[string]string{"en": {"name": "Check", "msg": "Hello", "theme": "Ignore"}})
	if words["name"] != "My check" || words["msg"] != "Hello" || s.Module("two.demo", nil)["name"] != "" || s.Text("theme") != "Тема" {
		t.Fatal(words)
	}
	if b.Resolve("gone", "gone").Language.ID != "ru" || b.Resolve("gone", "gone").Theme.ID != "doctor" {
		t.Fatal("нет резервной темы или языка")
	}
	for key := range standard.Languages["ru"].Messages {
		if standard.Languages["en"].Messages[key] == "" {
			t.Error(key)
		}
	}
}

func TestInvalidFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"themes/duplicate.json": `{"id":"doctor","name":"Fake","colors":{"accent":"#123456"}}`,
		"themes/escape.json":    `{"id":"x","name":"X","colors":{"accent":"\u001b[0m"}}`,
		"themes/broken.json":    `{}` + "{}", "themes/large.json": strings.Repeat("x", 257<<10),
		"languages/invalid.json": `{"id":"bad","name":"X","messages":{"title":"\u001b[3m"}}`,
		"languages/path.json":    `{"id":"../x","name":"X","messages":{"title":"a"}}`,
	}
	for path, body := range files {
		path = filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	b := Load(dir)
	if len(b.Warnings) != len(files) || len(b.Themes) != 2 || len(b.Languages) != 2 {
		t.Fatal(b.Warnings)
	}
}
