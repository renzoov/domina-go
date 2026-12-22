package main

import (
	"fmt"

	"golang.org/x/sync/errgroup"
)

func main() {
	var g errgroup.Group
	g.SetLimit(2) // nunca más de dos a la vez
	cuadrados := make([]int, 5)
	for i := range cuadrados {
		g.Go(func() error {
			cuadrados[i] = i * i
			return nil
		})
	}
	fmt.Println(g.Wait(), cuadrados)
}
