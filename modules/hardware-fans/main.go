package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("hardware.fans", "Обороты вентиляторов", "Fan speeds")
}
