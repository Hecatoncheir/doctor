package protocol

// Размеры и изменения объёма данных передаются в байтах.
type Memory struct {
	Capacity
	Cached      *uint64 `json:"cached,omitempty"`
	Buffers     *uint64 `json:"buffers,omitempty"`
	Reclaimable *uint64 `json:"reclaimable,omitempty"`
}
type Swap struct {
	Capacity
	In      *uint64 `json:"in,omitempty"`
	Out     *uint64 `json:"out,omitempty"`
	Seconds float64 `json:"seconds,omitempty"`
}
type ZRAM struct {
	Device     string `json:"device"`
	Algorithm  string `json:"algorithm,omitempty"`
	Size       uint64 `json:"size"`
	Original   uint64 `json:"original"`
	Compressed uint64 `json:"compressed"`
	Allocated  uint64 `json:"allocated"`
}
type OOM struct {
	Kills  *uint64 `json:"kills,omitempty"`
	Recent *int    `json:"recent,omitempty"`
}
type ECC struct {
	Controller  string  `json:"controller"`
	Corrected   *uint64 `json:"corrected,omitempty"`
	Uncorrected *uint64 `json:"uncorrected,omitempty"`
}
type DIMM struct {
	Slot       string `json:"slot"`
	Size       uint64 `json:"size"`
	Type       string `json:"type,omitempty"`
	Speed      uint32 `json:"speed,omitempty"`
	Configured uint32 `json:"configured,omitempty"`
}
type Growth struct {
	Samples   int         `json:"samples"`
	Seconds   float64     `json:"seconds"`
	Processes []RSSSeries `json:"processes"`
}
type RSSSeries struct {
	PID  int       `json:"pid"`
	Name string    `json:"name"`
	RSS  [5]uint64 `json:"rss"`
}
