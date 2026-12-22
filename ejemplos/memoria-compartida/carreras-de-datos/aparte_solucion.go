package main

import (
	"fmt"
	"sync"
)

func sumar(n int) int {
	var wg sync.WaitGroup
	partes := make([]int, n)
	for i := range n {
		wg.Go(func() {
			partes[i] = i
		})
	}
	wg.Wait()
	total := 0
	for _, p := range partes {
		total += p
	}
	return total
}

func main() {
	fmt.Println(sumar(100))
}
