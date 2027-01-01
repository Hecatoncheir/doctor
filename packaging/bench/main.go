// Фиксированный размер идентификатора позволяет создать разные модули
// для измерений, не включая в замер сотни запусков компилятора.
package main

import "os"

func main() {
	if os.Args[1] == "describe" {
		os.Stdout.WriteString(`{"api":1,"id":"bench.check0000","version":"1","name":"WASI"}`)
		return
	}
	os.Stdout.WriteString(`{"status":"INFO","message":"OK"}`)
}
