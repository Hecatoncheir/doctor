package facts

type Kernel struct {
	Running   string   `json:"running"`
	Installed []string `json:"installed"`
}

type ArchList struct {
	Changes []string `json:"changes,omitempty"`
	Total   int      `json:"total"`
	Items   []string `json:"items"`
	Skipped int      `json:"skipped,omitempty"`
}

type Initramfs struct {
	Name  string `json:"name"`
	Image bool   `json:"image"`
	Older bool   `json:"older"`
}

type ArchCache struct {
	Archives int   `json:"archives"`
	Bytes    int64 `json:"bytes"`
}

type Mirror struct {
	Position   int     `json:"position"`
	Active     bool    `json:"active"`
	Delay      *int    `json:"delay_seconds,omitempty"`
	Completion float64 `json:"completion"`
}

type Keyring struct {
	Version string `json:"version"`
	Age     int    `json:"age_days"`
}
