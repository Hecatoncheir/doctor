package protocol

// GPU описывает PCI-устройство. Пустая версия означает недоступные сведения.
type GPU struct {
	PCI    string `json:"pci"`
	Vendor string `json:"vendor"`
	Model  string `json:"model"`
	Driver string `json:"driver,omitempty"`
	Kernel string `json:"kernel,omitempty"`
	NVML   string `json:"nvml,omitempty"`
}

// GPUReading хранит только доступные показатели. Объёмы передаются в байтах.
// Для Reasons отсутствие данных отличается от пустого списка активных ограничений.
type GPUReading struct {
	PCI         string   `json:"pci"`
	Usage       *float64 `json:"usage,omitempty"`
	Used        *uint64  `json:"used,omitempty"`
	Total       *uint64  `json:"total,omitempty"`
	Temperature *float64 `json:"temperature,omitempty"`
	Slowdown    *float64 `json:"slowdown,omitempty"`
	Power       *float64 `json:"power,omitempty"`
	Limit       *float64 `json:"limit,omitempty"`
	Reasons     []string `json:"reasons"`
}

type VRAMProcess struct {
	PCI   string `json:"pci"`
	PID   int    `json:"pid"`
	Bytes uint64 `json:"bytes"`
}

type GraphicsEvents struct {
	XID   map[string]int `json:"xid"`
	Flip  int            `json:"flip"`
	Other int            `json:"other"`
}

type Displays struct {
	Source  string   `json:"source"`
	Outputs []string `json:"outputs"`
}

type Vulkan struct {
	ICDs    []string `json:"icds"`
	Devices []string `json:"devices"`
}
