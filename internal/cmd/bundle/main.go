// Команда bundle собирает официальные проверки с одной копией среды Go.
// Исходные модули остаются самостоятельными командами WASI.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if err := build(); err != nil {
		log.Fatal(err)
	}
}

func build() error {
	files, err := filepath.Glob("modules/*/main.go")
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("нет встроенных проверок")
	}
	// Временные копии меняют имена пакетов и точек входа только на время общей сборки.
	dir, err := os.MkdirTemp("builtin", ".pack-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	var imports, entries strings.Builder
	for i, file := range files {
		name := filepath.Base(filepath.Dir(file))
		pkg := fmt.Sprintf("m%d", i)
		if err := copyCheck(filepath.Dir(file), filepath.Join(dir, pkg)); err != nil {
			return err
		}
		fmt.Fprintf(&imports, "%s %q\n", pkg, "github.com/Hecatoncheir/doctor/"+filepath.ToSlash(dir)+"/"+pkg)
		fmt.Fprintf(&entries, "{%q, %s.Register},\n", name, pkg)
	}
	source := fmt.Sprintf(`package main
import (
 "os"
 "fmt"
 %s
)
var checks = []struct{name string; run func()}{
 %s
}

func main(){
 if os.Args[0]=="index" {
  // При describe каждая регистрация пишет один объект JSON.
  fmt.Print("[")
  for i,c:=range checks {
   if i>0 {fmt.Print(",")}
   fmt.Printf("{\"entry\":%%q,\"manifest\":",c.name)
   c.run()
   fmt.Print("}")
  }
  fmt.Print("]")
  return
 }
 for _,c:=range checks {
  if c.name==os.Args[0]{c.run();return}
 }
 os.Exit(2)
}
`, imports.String(), entries.String())
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0600); err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", "builtin/official.wasm", "./"+dir)
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func copyCheck(src, dst string) error {
	if err := os.Mkdir(dst, 0700); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(src, "*.go"))
	if err != nil {
		return err
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		f.Name.Name = "check"
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "main" {
				fn.Name.Name = "Register"
			}
		}
		var out bytes.Buffer
		if err := format.Node(&out, fs, f); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, filepath.Base(path)), out.Bytes(), 0600); err != nil {
			return err
		}
	}
	return nil
}
