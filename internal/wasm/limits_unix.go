//go:build linux || darwin

package wasm

import (
	"runtime"

	"golang.org/x/sys/unix"
)

func limitWorker() error {
	limits := map[int]uint64{
		unix.RLIMIT_CPU:    5,
		unix.RLIMIT_NOFILE: 64,
		unix.RLIMIT_CORE:   0,
		unix.RLIMIT_FSIZE:  0,
	}
	if runtime.GOOS == "linux" {
		limits[unix.RLIMIT_AS] = 2 << 30
	}
	for resource, limit := range limits {
		var current unix.Rlimit
		if err := unix.Getrlimit(resource, &current); err != nil {
			return err
		}
		cap := min(current.Cur, limit)
		if err := unix.Setrlimit(resource, &unix.Rlimit{Cur: cap, Max: cap}); err != nil {
			return err
		}
	}
	return nil
}
