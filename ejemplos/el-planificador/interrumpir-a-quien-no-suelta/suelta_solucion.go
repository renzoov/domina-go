package main

import (
	"context"
	"fmt"
)

func Sumar(ctx context.Context, n int) (int, error) {
	t := 0
	for i := range n {
		if i%1000 == 0 && ctx.Err() != nil {
			return 0, ctx.Err()
		}
		t += i
	}
	return t, nil
}

func main() {
	fmt.Println(Sumar(context.Background(), 5000))
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	_, err := Sumar(ctx, 5000)
	fmt.Println(err)
}
