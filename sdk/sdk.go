// Package sdk упрощает создание модулей Doctor на Go.
package sdk

import (
	"encoding/json"
	"fmt"
	"os"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type Tool = p.Tool
type Result = p.Result
type Capacity = p.Capacity
type ArchPackages = p.ArchPackages
type Temperature = p.Temperature
type NVMeHealth = p.NVMeHealth
type SMART = p.SMART
type Input = p.Input

// Check описывает проверку. Версия протокола подставляется автоматически.
type Check struct {
	ID, Name, Version string
	Platforms         []string
	Recommended       bool
	Requires          []string
	Tools             []Tool
	Run               func(Input) Result
}

func (c Check) Manifest() p.Manifest {
	return p.Manifest{
		API: p.API, ID: c.ID, Name: c.Name, Version: c.Version,
		Platforms: c.Platforms, Recommended: c.Recommended,
		Requires: c.Requires, Tools: c.Tools,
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
