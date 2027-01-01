package wasm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

const MaxBytes = 16 << 20
const maxInput = 1 << 20
const maxOutput = 64 << 10

type Engine struct{ wazero.Runtime }

type Module struct {
	p.Manifest
	code     wazero.CompiledModule
	entry    string
	external func() ([]byte, error)
}

func New(ctx context.Context) (*Engine, error) {
	cfg := wazero.NewRuntimeConfigInterpreter().WithMemoryLimitPages(1024).WithCloseOnContextDone(true)
	rt := wazero.NewRuntimeWithConfig(ctx, cfg)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		rt.Close(ctx)
		return nil, err
	}
	return &Engine{rt}, nil
}

type output struct {
	bytes.Buffer
	overflow bool
	limit    int
}

func (o *output) Write(b []byte) (int, error) {
	if len(b) > max(o.limit, maxOutput)-o.Len() {
		o.overflow = true
		return 0, io.ErrShortWrite
	}
	return o.Buffer.Write(b)
}

func (e *Engine) call(ctx context.Context, code wazero.CompiledModule, entry, op string, input any, result any) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	data, err := json.Marshal(input)
	if err != nil {
		return err
	}
	if len(data) > maxInput {
		return fmt.Errorf("превышен размер входных данных WASM")
	}
	var out output
	if entry == "index" {
		out.limit = 1 << 20
	}
	cfg := wazero.NewModuleConfig().WithName("").WithEnv("DOCTOR_CAPABILITIES", "workstation-v1").WithArgs(entry, op).WithStdin(bytes.NewReader(data)).WithStdout(&out)
	instance, err := e.InstantiateModule(ctx, code, cfg)
	if instance != nil {
		defer instance.Close(ctx)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if out.overflow {
		return fmt.Errorf("превышен размер ответа WASM")
	}
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if !utf8.Valid(out.Bytes()) {
		return fmt.Errorf("ответ WASM не в UTF-8")
	}
	if err := json.Unmarshal(out.Bytes(), result); err != nil {
		return fmt.Errorf("%s: неверный JSON: %w", op, err)
	}
	return nil
}

func (e *Engine) Load(ctx context.Context, data []byte) (*Module, error) {
	manifest, err := describe(ctx, data)
	if err != nil {
		return nil, err
	}
	m := &Module{Manifest: manifest}
	copyOfData := bytes.Clone(data)
	m.external = func() ([]byte, error) { return copyOfData, nil }
	return m, nil
}

func describe(ctx context.Context, data []byte) (p.Manifest, error) {
	var m p.Manifest
	if err := isolated(ctx, data, "describe", nil, &m); err != nil {
		return m, err
	}
	return m, validate(m)
}

func (e *Engine) execute(ctx context.Context, m *Module, input p.Input, result *p.Result) error {
	if m.external == nil {
		return e.call(ctx, m.code, m.entry, "check", input, result)
	}
	data, err := m.external()
	if err != nil {
		return err
	}
	return isolated(ctx, data, "check", input, result)
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_-]*)+$`)
var toolPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+@-]{0,95}$`)
var languagePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,47}$`)

func plain(s string, n int) bool {
	return strings.TrimSpace(s) != "" && len(s) <= n && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func validate(m p.Manifest) error {
	if m.API != p.API || !idPattern.MatchString(m.ID) || len(m.ID) > 96 || !plain(m.Name, 160) || !plain(m.Version, 32) {
		return fmt.Errorf("некорректное описание модуля или несовместимый API")
	}
	if err := validatePolicy(m); err != nil {
		return err
	}
	if len(m.Tools) > 16 || len(m.Requires) > 16 {
		return fmt.Errorf("слишком много зависимостей")
	}
	for lang, messages := range m.Translations {
		if !languagePattern.MatchString(lang) {
			return fmt.Errorf("неверный код языка")
		}
		for key, value := range messages {
			if !plain(key, 96) || !plain(value, 2048) {
				return fmt.Errorf("неверный перевод модуля")
			}
		}
	}
	for _, tool := range m.Tools {
		if !toolPattern.MatchString(tool.Binary) || !plain(tool.Description, 240) {
			return fmt.Errorf("неверное описание программы")
		}
		for _, pkg := range tool.Packages {
			if !toolPattern.MatchString(pkg) {
				return fmt.Errorf("недопустимое имя пакета")
			}
		}
	}
	return nil
}

func (e *Engine) Check(ctx context.Context, m *Module, input p.Input) p.Result {
	var r p.Result
	if err := e.execute(ctx, m, input, &r); err != nil {
		return p.Result{Status: "ERROR", Message: err.Error()}
	}
	switch r.Status {
	case "PASS", "INFO", "WARN", "FAIL", "CRITICAL", "UNKNOWN", "SKIP":
		if plain(r.Message, 2048) && validDetails(r.Details) && validMetrics(r.Metrics) && (r.UsedPercent == nil || *r.UsedPercent >= 0 && *r.UsedPercent <= 100) {
			return r
		}
	}
	return p.Result{Status: "ERROR", Message: "Неверный статус, текст или метрики результата"}
}

func validDetails(lines []string) bool {
	for _, line := range lines {
		if !plain(line, 2048) {
			return false
		}
	}
	return true
}

// Bundle применяется только к встроенному образу. Память и ввод каждой проверки
// по-прежнему изолированы, общим остаётся лишь скомпилированный код.
func (e *Engine) Bundle(ctx context.Context, data []byte) ([]*Module, error) {
	code, err := e.CompileModule(ctx, data)
	if err != nil {
		return nil, err
	}
	var index []struct {
		Entry    string     `json:"entry"`
		Manifest p.Manifest `json:"manifest"`
	}
	if err = e.call(ctx, code, "index", "describe", nil, &index); err != nil {
		return nil, err
	}
	if len(index) == 0 {
		return nil, fmt.Errorf("пустой каталог встроенных проверок")
	}
	modules := make([]*Module, 0, len(index))
	for _, item := range index {
		if err := validate(item.Manifest); err != nil {
			return nil, fmt.Errorf("%s: %w", item.Entry, err)
		}
		modules = append(modules, &Module{Manifest: item.Manifest, code: code, entry: item.Entry})
	}
	return modules, nil
}
