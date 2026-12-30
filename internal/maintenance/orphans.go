package maintenance

import "os"

// pacman -Qdtq не видит прямое использование инструментов вне пакетного менеджера.
var developerTools = map[string]string{
	"go": "go", "go-tools": "goimports", "cmake": "cmake", "make": "make",
	"ninja": "ninja", "meson": "meson", "gcc": "gcc", "clang": "clang",
	"llvm": "llvm-config", "rust": "cargo", "rustup": "rustup", "git": "git",
	"gdb": "gdb", "lldb": "lldb", "binutils": "ld", "base-devel": "",
	"pkgconf": "pkg-config", "autoconf": "autoconf", "automake": "automake",
	"nodejs": "node", "npm": "npm", "python": "python", "jdk-openjdk": "javac",
}

var projectFiles = map[string][]string{
	"go": {"go.mod", "go.work"}, "cmake": {"CMakeLists.txt"}, "make": {"Makefile", "GNUmakefile"},
	"rust": {"Cargo.toml"}, "rustup": {"Cargo.toml"}, "meson": {"meson.build"},
	"nodejs": {"package.json"}, "npm": {"package-lock.json"}, "python": {"pyproject.toml", "requirements.txt"},
}

func projectFile(pkg string) string {
	for _, name := range projectFiles[pkg] {
		if info, err := os.Stat(name); err == nil && info.Mode().IsRegular() {
			return name
		}
	}
	return ""
}

func (s System) orphanWarnings(names []string) map[string]string {
	warnings := map[string]string{}
	for _, name := range names {
		if name == "gcc-libs" {
			warnings[name] = "Библиотеки GCC могут требоваться локально собранным программам"
			continue
		}
		bin, known := developerTools[name]
		if !known {
			continue
		}
		if file := projectFile(name); file != "" {
			warnings[name] = "Может требоваться проекту · в текущем каталоге есть " + file
			continue
		}
		warnings[name] = "Инструмент разработки, проверьте использование в проектах"
		if bin != "" && s.Available(bin) {
			warnings[name] = "Инструмент разработки · " + bin + " доступен в PATH, проверьте использование в проектах"
		}
	}
	return warnings
}

func (p Plan) DisplayDetails() []string {
	lines := make([]string, len(p.Details))
	for i, line := range p.Details {
		lines[i] = line
		if warning := p.Warnings[line]; warning != "" {
			lines[i] = "⚠ " + line + " · " + warning
		}
	}
	return lines
}
