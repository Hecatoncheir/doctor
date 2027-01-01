package host

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Только числовая часть SMBIOS Type 17, без строк производителя и серийных номеров.
func dimms(root string) ([]p.DIMM, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	out := []p.DIMM{}
	found := false
	for _, entry := range entries {
		if !slotName.MatchString(entry.Name()) {
			continue
		}
		found = true
		file := filepath.Join(root, entry.Name(), "raw")
		data, err := os.ReadFile(file)
		if os.IsPermission(err) {
			return nil, os.ErrPermission
		}
		if err != nil {
			return nil, err
		}
		d, ok := parseDIMM(data)
		if ok {
			d.Slot = entry.Name()
			out = append(out, d)
		}
	}
	if !found && len(entries) > 0 {
		return nil, errors.ErrUnsupported
	}
	return out, nil
}

func parseDIMM(data []byte) (p.DIMM, bool) {
	var d p.DIMM
	if len(data) < 21 || data[0] != 17 || data[1] < 21 || int(data[1]) > len(data) {
		return d, false
	}
	raw := data[:data[1]]
	size := binary.LittleEndian.Uint16(raw[12:])
	switch {
	case size == 0 || size == 0xffff:
		return d, false
	case size == 0x7fff:
		if len(raw) < 32 {
			return d, false
		}
		d.Size = uint64(binary.LittleEndian.Uint32(raw[28:])&0x7fffffff) << 20
	case size&0x8000 != 0:
		d.Size = uint64(size&0x7fff) << 10
	default:
		d.Size = uint64(size) << 20
	}
	d.Type = map[byte]string{0x12: "DDR", 0x13: "DDR2", 0x18: "DDR3", 0x1a: "DDR4", 0x1e: "LPDDR4", 0x22: "DDR5", 0x23: "LPDDR5"}[raw[18]]
	d.Speed = dimmSpeed(raw, 21, 84)
	d.Configured = dimmSpeed(raw, 32, 88)
	return d, d.Size > 0
}

func dimmSpeed(data []byte, offset, extended int) uint32 {
	if len(data) < offset+2 {
		return 0
	}
	speed := binary.LittleEndian.Uint16(data[offset:])
	if speed != 0xffff {
		return uint32(speed)
	}
	if len(data) < extended+4 {
		return 0
	}
	return binary.LittleEndian.Uint32(data[extended:]) & 0x7fffffff
}
