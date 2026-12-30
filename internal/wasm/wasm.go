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
const maxOutput = 64 << 10

type Engine struct{ wazero.Runtime }

type Module struct {
	p.Manifest
	code wazero.CompiledModule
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
}

func (o *output) Write(b []byte) (int, error) {
	if len(b) > maxOutput-o.Len() {
		o.overflow = true
		return 0, io.ErrShortWrite
	}
	return o.Buffer.Write(b)
}

func (e *Engine) call(ctx context.Context, code wazero.CompiledModule, op string, input any, result any) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	data, err := json.Marshal(input)
	if err != nil {
		return err
	}
	if len(data) > 1<<20 {
		return fmt.Errorf("превышен размер входных данных WASM")
	}
	var out output
	cfg := wazero.NewModuleConfig().WithName("").WithArgs("doctor-module", op).WithStdin(bytes.NewReader(data)).WithStdout(&out)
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
	if len(data) > MaxBytes {
		return nil, fmt.Errorf("размер превышает 16 МиБ")
	}
	code, err := e.CompileModule(ctx, data)
	if err != nil {
		return nil, err
	}
	m := &Module{code: code}
	if code.ExportedFunctions()["_start"] == nil {
		err = fmt.Errorf("нет экспорта _start")
	} else {
		err = e.call(ctx, code, "describe", nil, &m.Manifest)
	}
	if err == nil {
		err = validate(m.Manifest)
	}
	if err != nil {
		code.Close(ctx)
		return nil, err
	}
	return m, nil
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_-]*)+$`)
var toolPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+@-]{0,95}$`)

func plain(s string, n int) bool {
	return strings.TrimSpace(s) != "" && len(s) <= n && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func validate(m p.Manifest) error {
	if m.API != p.API || !idPattern.MatchString(m.ID) || len(m.ID) > 96 || !plain(m.Name, 160) || !plain(m.Version, 32) {
		return fmt.Errorf("некорректное описание модуля или несовместимый API")
	}
	if len(m.Tools) > 16 || len(m.Requires) > 16 {
		return fmt.Errorf("слишком много зависимостей")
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
	if err := e.call(ctx, m.code, "check", input, &r); err != nil {
		return p.Result{Status: "ERROR", Message: err.Error()}
	}
	switch r.Status {
	case "PASS", "INFO", "WARN", "FAIL", "CRITICAL", "UNKNOWN", "SKIP":
		if plain(r.Message, 2048) && validDetails(r.Details) {
			return r
		}
	}
	return p.Result{Status: "ERROR", Message: "Неверный статус или текст результата"}
}

func validDetails(lines []string) bool {
	for _, line := range lines {
		if !plain(line, 2048) {
			return false
		}
	}
	return true
}
