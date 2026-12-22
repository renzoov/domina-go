package main

import (
	"context"
	"fmt"
	"iter"
)

func Vigilar(ctx context.Context, precios []int) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		for _, p := range precios {
			if err := ctx.Err(); err != nil {
				yield(0, err)
				return
			}
			if !yield(p, nil) {
				return
			}
		}
	}
}

func main() {
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	for p, err := range Vigilar(ctx, []int{250, 260, 270}) {
		if err != nil {
			fmt.Println("fin:", err)
			break
		}
		fmt.Println(p)
		if p == 260 {
			cancelar()
		}
	}
}
