//go:build !linux

package workstation

import (
	"context"
	"errors"
)

func Read(context.Context, string) (Data, error) {
	return Data{}, errors.New("источник доступен в Linux")
}
func Plan(context.Context, string, []string) (Cleanup, error) {
	return Cleanup{}, errors.New("очистка доступна в Linux")
}
