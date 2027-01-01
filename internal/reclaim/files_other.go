//go:build !linux

package reclaim

import "os"

func (Files) Add(string, os.FileInfo) {}
