//go:build !linux && !darwin && !windows

package desktop

import (
	"context"
	"errors"
	"net"
)

var errPlatform = errors.New("Doctor Desktop не поддерживает эту платформу")

func socketPath(bool) (string, error)       { return "", errPlatform }
func listen() (net.Listener, func(), error) { return nil, nil, errPlatform }

func available() bool                                { return false }
func dial(context.Context, string) (net.Conn, error) { return nil, errPlatform }
