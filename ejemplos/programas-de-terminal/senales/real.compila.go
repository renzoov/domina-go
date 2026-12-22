package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	reloj := time.NewTicker(time.Second)
	defer reloj.Stop()
	for {
		select {
		case <-reloj.C:
			fmt.Println("trabajando…")
		case <-ctx.Done():
			fmt.Println("cerrando con calma")
			return
		}
	}
}
