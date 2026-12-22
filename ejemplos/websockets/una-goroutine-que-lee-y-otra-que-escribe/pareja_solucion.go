package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func escribir(ctx context.Context, salida <-chan string) {
	defer fmt.Println("adiós")
	for {
		select {
		case m := <-salida:
			fmt.Println("→", m)
		case <-ctx.Done():
			return
		}
	}
}

func main() {
	ctx, cancelar := context.WithCancel(context.Background())
	salida := make(chan string)
	var wg sync.WaitGroup
	wg.Go(func() { escribir(ctx, salida) })
	for _, m := range []string{"hola", "¿qué tal?"} {
		select {
		case salida <- m:
		case <-time.After(time.Second):
			fmt.Println("nadie escribe")
		}
	}
	cancelar()
	wg.Wait()
}
