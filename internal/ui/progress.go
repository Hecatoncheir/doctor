package ui

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/term"
)

// Показываем время только при долгом ожидании, сохраняя чистый вывод в каналах.
func Progress(title string) func() {
	if !Interactive() || !term.IsTerminal(int(os.Stderr.Fd())) {
		return func() {}
	}
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		start := time.Now()
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case now := <-ticker.C:
				fmt.Fprintf(os.Stderr, "\r%s … %s", Clean(title), now.Sub(start).Round(time.Second))
			}
		}
	}()
	return func() { close(done); <-stopped; fmt.Fprint(os.Stderr, "\r\x1b[K") }
}
