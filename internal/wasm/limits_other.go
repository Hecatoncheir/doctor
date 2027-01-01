//go:build !linux && !windows && !darwin

package wasm

import "errors"

func limitWorker() error {
	return errors.New("изоляция внешних модулей недоступна на этой ОС")
}
