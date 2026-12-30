package host

import (
	"os"
	"strings"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"golang.org/x/sys/unix"
)

func localMounts() ([]p.Mount, error) {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil, err
	}
	mounts := []p.Mount{}
	index := map[string]int{}
	for line := range strings.Lines(string(data)) {
		v, ok := parseMount(line)
		if !ok {
			continue
		}
		i, found := index[v.Device]
		if found && !mounts[i].ReadOnly && mounts[i].Space.Total > 0 {
			continue
		}
		var stat unix.Statfs_t
		if unix.Statfs(v.Path, &stat) == nil {
			v.Space = p.Capacity{Total: stat.Blocks * uint64(stat.Bsize), Available: stat.Bavail * uint64(stat.Bsize)}
			v.Inodes = p.Capacity{Total: stat.Files, Available: stat.Ffree}
		}
		v.Path = mountLabel(v.Path)
		if !found {
			index[v.Device] = len(mounts)
			mounts = append(mounts, v)
		} else if v.Space.Total > 0 && (!v.ReadOnly || mounts[i].Space.Total == 0) {
			mounts[i] = v
		}
	}
	return mounts, nil
}
