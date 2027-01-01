package reclaim

import (
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func device(dev uint64) string { return fmt.Sprintf("%d:%d", unix.Major(dev), unix.Minor(dev)) }

func homeDevice() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	info, err := os.Stat(home)
	if err != nil || !info.IsDir() {
		return ""
	}
	return device(info.Sys().(*syscall.Stat_t).Dev)
}

func (files Files) Add(source string, info os.FileInfo) {
	st := info.Sys().(*syscall.Stat_t)
	if st.Nlink != 1 || !info.Mode().IsRegular() {
		return
	}
	key := file{device(st.Dev), st.Ino}
	if _, exists := files[key]; !exists {
		// Разреженные файлы занимают меньше места, чем их логический размер.
		files[key] = candidate{source, min(uint64(info.Size()), uint64(st.Blocks)*512)}
	}
}
