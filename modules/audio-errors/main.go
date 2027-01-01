package main

import "github.com/Hecatoncheir/doctor/internal/devicecheck"

func main() {
	devicecheck.Register("audio.errors", "Сбои воспроизведения", "Audio playback errors")
}
