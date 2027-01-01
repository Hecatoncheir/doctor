// Package presentation загружает оформление и словари независимо от движка проверок.
package presentation

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed themes/*.json languages/*.json
var builtins embed.FS

type Theme struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Colors map[string]string `json:"colors"`
}

type Language struct {
	ID       string                       `json:"id"`
	Name     string                       `json:"name"`
	Messages map[string]string            `json:"messages"`
	Modules  map[string]map[string]string `json:"modules,omitempty"`
}

type Bundle struct {
	Themes    map[string]Theme
	Languages map[string]Language
	Warnings  []string
}

type Style struct {
	Theme
	Language Language
}

var id = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,47}$`)
var color = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func printable(s string, limit int) bool {
	return len(s) <= limit && strings.TrimSpace(s) != "" && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func validMessages(m map[string]string) bool {
	for k, v := range m {
		if !printable(k, 96) || !printable(v, 2048) {
			return false
		}
	}
	return true
}

func decode(data []byte, target any) error {
	if len(data) > 256<<10 || !utf8.Valid(data) || !json.Valid(data) {
		return fmt.Errorf("ожидается JSON в UTF-8 до 256 КиБ")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(target)
}

func (b *Bundle) addTheme(data []byte) error {
	var t Theme
	if err := decode(data, &t); err != nil {
		return err
	}
	if !id.MatchString(t.ID) || !printable(t.Name, 80) || b.Themes[t.ID].ID != "" || len(t.Colors) == 0 {
		return fmt.Errorf("проверьте id, name и colors темы")
	}
	base := maps.Clone(b.Themes["doctor"].Colors)
	if base == nil {
		base = map[string]string{}
	}
	for role, value := range t.Colors {
		if !color.MatchString(value) || (len(b.Themes) > 0 && base[role] == "") {
			return fmt.Errorf("неверный цвет %q", role)
		}
		base[role] = value
	}
	t.Colors = base
	b.Themes[t.ID] = t
	return nil
}

func (b *Bundle) addLanguage(data []byte) error {
	var l Language
	if err := decode(data, &l); err != nil {
		return err
	}
	if !id.MatchString(l.ID) || !printable(l.Name, 80) || b.Languages[l.ID].ID != "" || len(l.Messages) == 0 || !validMessages(l.Messages) {
		return fmt.Errorf("проверьте id, name и messages языка")
	}
	for module, words := range l.Modules {
		if !printable(module, 96) || !validMessages(words) {
			return fmt.Errorf("некорректный перевод модуля")
		}
	}
	b.Languages[l.ID] = l
	return nil
}

func readFile(files fs.FS, path string) ([]byte, error) {
	f, err := files.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, (256<<10)+1))
}

func (b *Bundle) load(files fs.FS, dir string, add func([]byte) error) {
	entries, err := fs.ReadDir(files, dir)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		b.Warnings = append(b.Warnings, err.Error())
		return
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := dir + "/" + entry.Name()
		data, err := readFile(files, path)
		if err == nil {
			err = add(data)
		}
		if err != nil {
			b.Warnings = append(b.Warnings, fmt.Sprintf("%s · %v", path, err))
		}
	}
}

func defaults() Bundle {
	b := Bundle{Themes: map[string]Theme{}, Languages: map[string]Language{}}
	b.load(builtins, "themes", b.addTheme)
	b.load(builtins, "languages", b.addLanguage)
	return b
}

var standard = defaults()

// Builtin не читает пользовательские файлы при работе с повышенными правами.
func Builtin(language string) Style { return standard.Resolve("", language) }

func Load(dir string) Bundle {
	b := Bundle{Themes: maps.Clone(standard.Themes), Languages: maps.Clone(standard.Languages)}
	files := os.DirFS(dir)
	b.load(files, "themes", b.addTheme)
	b.load(files, "languages", b.addLanguage)
	return b
}

func (b Bundle) Resolve(theme, language string) Style {
	return Style{b.Themes[theme], b.Languages[language]}.WithDefaults()
}

func (s Style) WithDefaults() Style {
	if s.Theme.ID == "" {
		s.Theme = standard.Themes["doctor"]
	}
	if s.Language.ID == "" {
		s.Language = standard.Languages["ru"]
	}
	return s
}

func (s Style) Text(key string) string {
	if v := s.Language.Messages[key]; v != "" {
		return v
	}
	if v := standard.Languages["ru"].Messages[key]; v != "" {
		return v
	}
	return key
}

// Module не отдаёт гостю словари интерфейса и других проверок.
func (s Style) Module(module string, translations map[string]map[string]string) map[string]string {
	lang := s.WithDefaults().Language
	base, _, _ := strings.Cut(lang.ID, "-")
	words := map[string]string{}
	maps.Copy(words, translations[base])
	maps.Copy(words, translations[lang.ID])
	maps.Copy(words, lang.Modules[module])
	return words
}
