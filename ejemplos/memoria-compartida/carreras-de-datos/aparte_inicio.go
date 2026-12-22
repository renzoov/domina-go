package main

import (
	"fmt"
	"sync"
)

func sumar(n int) int {
	var wg sync.WaitGroup
	partes := make([]int, n)
	total := 0
	for i := range n {
		wg.Go(func() {
			total += i // carrera
		})
	}
	wg.Wait()
	_ = partes
	return total
}

func main() {
	fmt.Println(sumar(100))
}
