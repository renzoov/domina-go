package main

import (
	"context"
	"fmt"
	"time"
)

func pedir(ctx context.Context, nombre string, tarda time.Duration, r chan<- string) {
	select {
	case <-time.After(tarda):
		r <- nombre
	case <-ctx.Done():
	}
}

func main() {
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	r := make(chan string, 2) // sitio para todas: nadie se queda atascado
	go pedir(ctx, "Lima", 5*time.Millisecond, r)
	go pedir(ctx, "Madrid", time.Minute, r)
	fmt.Println("gana", <-r)
}
