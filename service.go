package main

import (
	"context"
	"errors"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// GUI владеет дочерним процессом и анонимными каналами. Сетевой адрес,
// постоянный сокет и привилегированный посредник не требуются.
func serveLocal(ctx context.Context) error {
	for _, file := range []*os.File{os.Stdin, os.Stdout} {
		info, err := file.Stat()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeNamedPipe == 0 {
			return errors.New("doctor service ожидает каналы stdin и stdout родительского приложения")
		}
	}
	return localServer(false).Run(ctx, &mcp.StdioTransport{})
}
