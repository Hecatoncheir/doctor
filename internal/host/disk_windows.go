package host

import (
	"os"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"golang.org/x/sys/windows"
)

func space() (any, error) {
	path, err := windows.UTF16PtrFromString(os.Getenv("SystemDrive") + `\`)
	if err != nil {
		return nil, err
	}
	var c p.Capacity
	err = windows.GetDiskFreeSpaceEx(path, &c.Available, &c.Total, nil)
	return c, err
}
