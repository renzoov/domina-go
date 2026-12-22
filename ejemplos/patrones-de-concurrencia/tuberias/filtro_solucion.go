package main

import (
	"context"
	"fmt"
)

func pares(ctx context.Context, entra <-chan int) <-chan int {
	sale := make(chan int)
	go func() {
		defer close(sale)
		for x := range entra {
			if x%2 != 0 {
				continue
			}
			select {
			case sale <- x:
			case <-ctx.Done():
				return
			}
		}
	}()
	return sale
}

func main() {
	entra := make(chan int)
	go func() {
		defer close(entra)
		for i := range 7 {
			entra <- i
		}
	}()
	for x := range pares(context.Background(), entra) {
		fmt.Print(x, " ")
	}
}
