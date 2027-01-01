package facts

// Device содержит только поля, выбранные адаптером конкретного источника.
type Device struct {
 Name string `json:"name"`
 State string `json:"state,omitempty"`
 Values map[string]float64 `json:"values,omitempty"`
}
