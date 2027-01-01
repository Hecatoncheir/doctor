//go:build !linux

package desktop

import (
	"errors"
	"net"
)

var errPlatform = errors.New("Doctor Desktop пока поддерживает Linux")

func socketPath(bool) (string, error)       { return "", errPlatform }
func listen() (net.Listener, func(), error) { return nil, nil, errPlatform }
