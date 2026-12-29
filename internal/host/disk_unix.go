//go:build linux || darwin

package host

import (
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"golang.org/x/sys/unix"
)

func space() (any, error) {
	var s unix.Statfs_t
	if err := unix.Statfs("/", &s); err != nil {
		return nil, err
	}
	return p.Capacity{Total: s.Blocks * uint64(s.Bsize), Available: s.Bavail * uint64(s.Bsize)}, nil
}
