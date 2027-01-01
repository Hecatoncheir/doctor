package wasm

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Минимальный исполняемый модуль с функцией _start без импортов.
func fixture(body []byte, pages uint32) []byte {
	code := []byte{
		0, 'a', 's', 'm', 1, 0, 0, 0,
		1, 4, 1, 0x60, 0, 0, // тип () -> ()
		3, 2, 1, 0, // функция
	}
	if pages > 0 {
		code = append(code, 5, 4, 1, 0, byte(pages&127)|128, byte(pages>>7))
	}
	code = append(code, 7, 10, 1, 6, '_', 's', 't', 'a', 'r', 't', 0, 0)
	code = append(code, 10, byte(len(body)+4), 1, byte(len(body)+2), 0)
	return append(append(code, body...), 0x0b)
}

func TestWorkerFailures(t *testing.T) {
	e, err := New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close(t.Context())
	for _, test := range []struct {
		name   string
		data   []byte
		reason string
	}{
		{"empty", fixture(nil, 0), "JSON"},
		{"memory", fixture(nil, 1025), "memory"},
		{"trap", fixture([]byte{0}, 0), "исполнитель"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := e.Load(t.Context(), test.data)
			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("%v", err)
			}
		})
	}
	loop := fixture([]byte{3, 0x40, 0x0c, 0, 0x0b}, 0)
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, err := e.Load(ctx, loop); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("%v", err)
	}
	if _, err := e.Load(t.Context(), loop); err == nil || !strings.Contains(err.Error(), "deadline exceeded") {
		t.Fatalf("тайм-аут: %v", err)
	}
	if err := validate(p.Manifest{API: p.API + 1, ID: "storage.x", Name: "Новый API", Version: "1"}); err == nil {
		t.Fatal("неизвестная версия API")
	}
	if _, err := e.Load(t.Context(), fixture(nil, 0)); err == nil || !strings.Contains(err.Error(), "JSON") {
		t.Fatalf("после тайм-аута: %v", err)
	}
}
