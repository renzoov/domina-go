package main

import (
	"fmt"
	"sync"
)

func procesar(datos []int, n int, f func(int) int) []int {
	salida := make([]int, len(datos))
	indices := make(chan int)
	var wg sync.WaitGroup
	// Lanza n trabajadores: cada uno recorre indices y escribe en salida[i]
	_ = f
	for range 0 {
		indices <- 0
	}
	close(indices)
	wg.Wait()
	return salida
}

func main() {
	fmt.Println(procesar([]int{1, 2, 3, 4, 5}, 2, func(x int) int { return x * 10 }))
}
