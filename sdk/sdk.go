// Package sdk упрощает создание модулей Doctor на Go.
package sdk

import (
	"encoding/json"
	"fmt"
	"os"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type Monitoring = p.Monitoring
type Execution = p.Execution
type Metric = p.Metric
type FstabEntry = p.FstabEntry
type BtrfsHealth = p.BtrfsHealth
type Snapshots = p.Snapshots
type ATAHealth = p.ATAHealth
type TrimVolume = p.TrimVolume
type Trim = p.Trim
type Mount = p.Mount
type DiskUsage = p.DiskUsage
type DiskItem = p.DiskItem
type DiskSample = p.DiskSample
type DiskCounters = p.DiskCounters
type GPU = p.GPU
type GPUReading = p.GPUReading
type VRAMProcess = p.VRAMProcess
type GraphicsEvents = p.GraphicsEvents
type Displays = p.Displays
type Vulkan = p.Vulkan
type CPUUsage = p.CPUUsage
type CPUTime = p.CPUTime
type CPUFrequency = p.CPUFrequency
type Processes = p.Processes
type Process = p.Process
type Load = p.Load
type Pressure = p.Pressure
type Tool = p.Tool
type Result = p.Result
type Memory = p.Memory
type Swap = p.Swap
type ZRAM = p.ZRAM
type OOM = p.OOM
type ECC = p.ECC
type DIMM = p.DIMM
type Growth = p.Growth
type RSSSeries = p.RSSSeries
type Capacity = p.Capacity
type ArchPackages = p.ArchPackages
type Temperature = p.Temperature
type NVMeHealth = p.NVMeHealth
type SMART = p.SMART
type Input = p.Input
type Translations = p.Translations

// Check описывает проверку. Версия протокола подставляется автоматически.
type Check struct {
	Category          string
	Profiles          []string
	Monitoring        *Monitoring
	Execution         *Execution
	ID, Name, Version string
	Platforms         []string
	Recommended       bool
	Requires          []string
	Tools             []Tool
	Translations      Translations
	Run               func(Input) Result
}

func (c Check) Manifest() p.Manifest {
	return p.Manifest{
		Category: c.Category, Profiles: c.Profiles, Monitoring: c.Monitoring, Execution: c.Execution,
		API: p.API, ID: c.ID, Name: c.Name, Version: c.Version,
		Platforms: c.Platforms, Recommended: c.Recommended,
		Requires: c.Requires, Tools: c.Tools, Translations: c.Translations,
	}
}

// Fact декодирует одно измерение. Отсутствие данных отличается от нулевого значения.
func Fact[T any](in Input, key string) (T, error) {
	var value T
	raw, ok := in.Facts[key]
	if !ok || string(raw) == "null" {
		return value, fmt.Errorf("нет данных %s", key)
	}
	err := json.Unmarshal(raw, &value)
	return value, err
}

func Pass(text string) Result { return Result{Status: "PASS", Message: text} }

func Info(text string) Result { return Result{Status: "INFO", Message: text} }

func Warn(text string) Result { return Result{Status: "WARN", Message: text} }

func Fail(text string) Result { return Result{Status: "FAIL", Message: text} }

func Critical(text string) Result { return Result{Status: "CRITICAL", Message: text} }

func Unknown(text string) Result { return Result{Status: "UNKNOWN", Message: text} }

func Skip(text string) Result { return Result{Status: "SKIP", Message: text} }

// Register обслуживает одну операцию WASI, переданную Doctor.
func Register(c Check) {
	if len(os.Args) != 2 {
		os.Exit(2)
	}
	var response any
	switch os.Args[1] {
	case "describe":
		response = c.Manifest()
	case "check":
		var input Input
		if json.NewDecoder(os.Stdin).Decode(&input) != nil || c.Run == nil {
			os.Exit(2)
		}
		response = c.Run(input)
	default:
		os.Exit(2)
	}
	if json.NewEncoder(os.Stdout).Encode(response) != nil {
		os.Exit(1)
	}
}

// Percent создаёт метрику для шкалы от нуля до ста.
func Percent(key, label string, v float64) Metric {
	lo, hi := 0., 100.
	return Metric{Key: key, Label: label, Value: v, Unit: "%", Kind: "gauge", Min: &lo, Max: &hi}
}
