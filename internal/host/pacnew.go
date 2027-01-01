package host

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const configLimit = 256 << 10

func configBytes(path string) ([]byte, bool) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > configLimit {
		return nil, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(f, configLimit+1))
	return data, err == nil && len(data) <= configLimit && utf8.Valid(data) && !bytes.ContainsRune(data, 0)
}

// За границы хоста выходит только класс различий, без строк и значений.
func configChange(path string) string {
	old, ok := configBytes(strings.TrimSuffix(path, ".pacnew"))
	if !ok {
		return "unreadable"
	}
	next, ok := configBytes(path)
	if !ok {
		return "unreadable"
	}
	if bytes.Equal(old, next) {
		return "identical"
	}
	a, b := activeLines(old), activeLines(next)
	if slices.Equal(a, b) {
		return "comments"
	}
	if filepath.Base(path) == "locale.gen.pacnew" {
		locales := map[string]bool{}
		for _, line := range b {
			locales[strings.Join(strings.Fields(line), " ")] = true
		}
		for _, locale := range a {
			if !locales[strings.Join(strings.Fields(locale), " ")] {
				return "locale"
			}
		}
	}
	return "changed"
}

func activeLines(data []byte) []string {
	var result []string
	for line := range strings.Lines(string(data)) {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			result = append(result, strings.TrimSuffix(line, "\n"))
		}
	}
	return result
}
