//go:build !linux

package host

import (
	"context"
	"errors"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func deletedFiles(context.Context) (p.DiskUsage, error) {
	return p.DiskUsage{}, errors.New("для этой ОС нет источника данных")
}
func largeDirs(context.Context) (p.DiskUsage, error) {
	return p.DiskUsage{}, errors.New("для этой ОС нет источника данных")
}
