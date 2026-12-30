//go:build !linux

package host

import (
	"errors"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func localMounts() ([]p.Mount, error) {
	return nil, errors.New("для этой ОС нет источника данных")
}
