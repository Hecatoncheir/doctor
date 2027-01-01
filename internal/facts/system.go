package facts

// EventGroup не содержит текст журнала, идентификаторы пользователей или имена файлов.
type EventGroup struct {
	CPUVendor string `json:"cpu_vendor,omitempty"`
	Compared  *int   `json:"boots_compared,omitempty"`
	Seen      int    `json:"boots_seen,omitempty"`
	Limited   int    `json:"limited_samples,omitempty"`
	Kind      string `json:"kind"`
	Count     int    `json:"count"`
	First     string `json:"first"`
	Last      string `json:"last"`
}

type UnitState struct {
	Total  int      `json:"total"`
	Failed []string `json:"failed"`
}

type ProcessMapping struct {
	PID       int      `json:"pid"`
	Name      string   `json:"name,omitempty"`
	Libraries []string `json:"libraries"`
}

type ProcessState struct {
	Mappings []ProcessMapping `json:"mappings,omitempty"`
	Checked  int              `json:"checked"`
	Skipped  int              `json:"skipped"`
	Count    int              `json:"count"`
	PIDs     []int            `json:"pids"`
}

type Limit struct {
	Used uint64 `json:"used"`
	Max  uint64 `json:"max"`
}

type Limits struct {
	Files   Limit `json:"files"`
	Threads Limit `json:"threads"`
}

type Boot struct {
	Total     float64 `json:"total_seconds"`
	Userspace float64 `json:"userspace_seconds"`
}

type StartupUnit struct {
	Critical *bool   `json:"critical_chain,omitempty"`
	Name     string  `json:"name"`
	Seconds  float64 `json:"seconds"`
}
