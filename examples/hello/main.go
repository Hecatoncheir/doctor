// Пример автономной команды WASI без зависимостей от Doctor.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		os.Exit(2)
	}
	switch os.Args[1] {
	case "describe":
		fmt.Println(`{"api":1,"id":"example.hello","version":"1.0.0","name":"Пример WASI"}`)
	case "check":
		var input struct{ OS, Arch string }
		if json.NewDecoder(os.Stdin).Decode(&input) != nil {
			os.Exit(1)
		}
		json.NewEncoder(os.Stdout).Encode(map[string]string{"status": "INFO", "message": "Модуль работает · " + input.OS + "/" + input.Arch})
	default:
		os.Exit(2)
	}
}
