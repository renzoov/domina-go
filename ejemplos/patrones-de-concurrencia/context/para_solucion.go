package main

import (
	"context"
	"fmt"
)

func contar(ctx context.Context) <-chan int {
	c := make(chan int)
	go func() {
		defer close(c)
		for i := 1; ; i++ {
			select {
			case c <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return c
}

func main() {
	ctx, cancelar := context.WithCancel(context.Background())
	c := contar(ctx)
	suma := 0
	for n := range c {
		suma += n
		if n == 10 {
			cancelar()
			break
		}
	}
	cancelar()
	fmt.Println(suma)
}
