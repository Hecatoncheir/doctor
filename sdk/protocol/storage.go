package protocol

// Mount содержит ёмкости в байтах и число inode. Нулевой итог означает
// отсутствие счётчика, а нулевой остаток при известном итоге — исчерпание.
type Mount struct {
	Device   string   `json:"device"`
	Path     string   `json:"path"`
	Type     string   `json:"type"`
	Space    Capacity `json:"space"`
	Inodes   Capacity `json:"inodes"`
	ReadOnly bool     `json:"read_only"`
}

type DiskCounters struct {
	Reads        uint64 `json:"reads"`
	ReadSectors  uint64 `json:"read_sectors"`
	ReadMS       uint64 `json:"read_ms"`
	Writes       uint64 `json:"writes"`
	WriteSectors uint64 `json:"write_sectors"`
	WriteMS      uint64 `json:"write_ms"`
}

type DiskSample struct {
	Seconds float64                 `json:"seconds"`
	Before  map[string]DiskCounters `json:"before"`
	After   map[string]DiskCounters `json:"after"`
}

// ATAHealth содержит только выбранные показатели SMART, без серийного номера.
type ATAHealth struct {
	Device        string  `json:"device"`
	Model         string  `json:"model,omitempty"`
	Rotational    *bool   `json:"rotational,omitempty"`
	Error         string  `json:"error,omitempty"`
	ExitCode      int     `json:"exit_code"`
	Passed        *bool   `json:"passed,omitempty"`
	Temperature   *int    `json:"temperature,omitempty"`
	Reallocated   *uint64 `json:"reallocated,omitempty"`
	Pending       *uint64 `json:"pending,omitempty"`
	Uncorrectable *uint64 `json:"uncorrectable,omitempty"`
	CRC           *uint64 `json:"crc,omitempty"`
}

type TrimVolume struct {
	Path       string  `json:"path"`
	Device     string  `json:"device"`
	DiscardMax *uint64 `json:"discard_max,omitempty"`
	Online     bool    `json:"online"`
}

type Trim struct {
	Volumes       []TrimVolume `json:"volumes"`
	Timer         string       `json:"timer,omitempty"`
	Enabled       string       `json:"enabled,omitempty"`
	Last          string       `json:"last,omitempty"`
	Next          string       `json:"next,omitempty"`
	ServiceResult string       `json:"service_result,omitempty"`
}

// FstabEntry описывает локальное монтирование без UUID, меток и опций с паролями.
type FstabEntry struct {
	Line     int    `json:"line"`
	Path     string `json:"path,omitempty"`
	Optional bool   `json:"optional,omitempty"`
	Invalid  bool   `json:"invalid,omitempty"`
	Mounted  bool   `json:"mounted,omitempty"`
	Present  *bool  `json:"present,omitempty"`
	Matches  *bool  `json:"matches,omitempty"`
}

// BtrfsHealth — суммарные счётчики устройств одной файловой системы.
type BtrfsHealth struct {
	Path        string            `json:"path"`
	Errors      map[string]uint64 `json:"errors"`
	Scrub       string            `json:"scrub,omitempty"`
	ScrubErrors *bool             `json:"scrub_errors,omitempty"`
}

// Snapshots не раскрывает имён и путей снимков. Размер доступен при полном учёте qgroup.
type Snapshots struct {
	Path      string  `json:"path"`
	Count     *int    `json:"count,omitempty"`
	Exclusive *uint64 `json:"exclusive,omitempty"`
}

// DiskUsage описывает только распределённые блоки. Largest содержит не более 10 записей.
type DiskUsage struct {
	Bytes   uint64     `json:"bytes"`
	Count   int        `json:"count"`
	Skipped int        `json:"skipped"`
	Largest []DiskItem `json:"largest"`
}

type DiskItem struct {
	Label string `json:"label"`
	Bytes uint64 `json:"bytes"`
}
