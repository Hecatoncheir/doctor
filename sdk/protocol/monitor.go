package protocol

import (
	"encoding/json"
	"fmt"
)

// Monitoring задаёт частоту повторных замеров в секундах.
type Monitoring struct {
	Supported bool `json:"supported"`
	Interval  int  `json:"interval,omitempty"`
}

// Execution описывает требования, но не предоставляет модулю полномочий.
type Execution struct {
	Cost       string `json:"cost,omitempty"`
	Network    bool   `json:"network,omitempty"`
	Privileged bool   `json:"privileged,omitempty"`
}

type Metric struct {
	Key   string   `json:"key"`
	Label string   `json:"label"`
	Value float64  `json:"value"`
	Unit  string   `json:"unit,omitempty"`
	Kind  string   `json:"kind"`
	Min   *float64 `json:"min,omitempty"`
	Max   *float64 `json:"max,omitempty"`
}

type CPUTime struct {
	Busy  uint64 `json:"busy"`
	Total uint64 `json:"total"`
}

type CPUUsage struct {
	Before map[string]CPUTime `json:"before"`
	After  map[string]CPUTime `json:"after"`
}

type Load struct {
	Averages [3]float64 `json:"averages"`
	CPUs     int        `json:"cpus"`
}

// Pressure содержит средние доли задержек за 10, 60 и 300 секунд.
type Pressure map[string][3]float64

// CPUFrequency содержит значения CPUFreq в кГц. Нулевые пределы означают отсутствие данных.
type CPUFrequency struct {
	Policy  string `json:"policy"`
	Current uint64 `json:"current"`
	Min     uint64 `json:"min,omitempty"`
	Max     uint64 `json:"max,omitempty"`
}

type Process struct {
	PID  int     `json:"pid"`
	Name string  `json:"name"`
	CPU  float64 `json:"cpu"`
	RSS  uint64  `json:"rss"`
}

type Processes struct {
	CPU    []Process `json:"cpu"`
	Memory []Process `json:"memory"`
}

// UnmarshalJSON отличает измеренный ноль от пропущенного значения.
func (m *Metric) UnmarshalJSON(data []byte) error {
	type plain Metric
	var raw struct {
		plain
		Value *float64 `json:"value"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Value == nil {
		return fmt.Errorf("нет значения метрики")
	}
	*m = Metric(raw.plain)
	m.Value = *raw.Value
	return nil
}
