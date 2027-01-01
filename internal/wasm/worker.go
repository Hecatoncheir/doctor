package wasm

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const workerFlag = "--doctor-wasm-worker-v1"

// Дочерний процесс запускается до загрузки конфигурации, модулей и MCP.
// Служебный режим доступен и в тестовом бинарном файле.
func init() {
	if len(os.Args) != 3 || os.Args[1] != workerFlag {
		return
	}
	if err := serveWorker(os.Args[2]); err != nil {
		fmt.Fprint(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(0)
}

func serveWorker(op string) error {
	if op != "describe" && op != "check" {
		return errors.New("неизвестная операция WASM")
	}
	if err := limitWorker(); err != nil {
		return fmt.Errorf("лимиты исполнителя: %w", err)
	}
	var n uint32
	if err := binary.Read(os.Stdin, binary.LittleEndian, &n); err != nil || n > MaxBytes {
		return errors.New("неверный размер модуля")
	}
	data := make([]byte, n)
	if _, err := io.ReadFull(os.Stdin, data); err != nil {
		return err
	}
	input, err := io.ReadAll(io.LimitReader(os.Stdin, maxInput+1))
	if err != nil || len(input) > maxInput || !json.Valid(input) {
		return errors.New("неверный запрос WASM")
	}
	ctx := context.Background()
	e, err := New(ctx)
	if err != nil {
		return err
	}
	defer e.Close(ctx)
	code, err := e.CompileModule(ctx, data)
	if err != nil {
		return err
	}
	defer code.Close(ctx)
	if code.ExportedFunctions()["_start"] == nil {
		return errors.New("нет экспорта _start")
	}
	var result json.RawMessage
	if err = e.call(ctx, code, "doctor-module", op, json.RawMessage(input), &result); err != nil {
		return err
	}
	_, err = os.Stdout.Write(result)
	return err
}

var slots = make(chan struct{}, 4)

func isolated(ctx context.Context, data []byte, op string, input any, result any) error {
	if len(data) > MaxBytes {
		return errors.New("размер превышает 16 МиБ")
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return err
	}
	if len(payload) > maxInput {
		return errors.New("превышен размер входных данных WASM")
	}
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, workerFlag, op)
	cmd.Env = []string{"GOMAXPROCS=1", "GOMEMLIMIT=192MiB", "GOTRACEBACK=none"}
	cmd.WaitDelay = time.Second
	var header [4]byte
	binary.LittleEndian.PutUint32(header[:], uint32(len(data)))
	cmd.Stdin = io.MultiReader(bytes.NewReader(header[:]), bytes.NewReader(data), bytes.NewReader(payload))
	var out, diagnostic output
	cmd.Stdout, cmd.Stderr = &out, &diagnostic
	if err = cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if diagnostic.Len() > 0 && plain(diagnostic.String(), 2048) {
			return errors.New(diagnostic.String())
		}
		return fmt.Errorf("исполнитель WASM остановлен: %w", err)
	}
	if out.overflow {
		return errors.New("превышен размер ответа WASM")
	}
	return json.Unmarshal(out.Bytes(), result)
}
