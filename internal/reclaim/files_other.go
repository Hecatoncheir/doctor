//go:build !linux

package reclaim

import "os"

func homeDevice() string              { return "" }
func (Files) Add(string, os.FileInfo) {}
