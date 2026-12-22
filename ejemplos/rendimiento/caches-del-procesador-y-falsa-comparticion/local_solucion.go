package main

import (
	"fmt"
	"sync"
)

func Sumar(ns []int, trabajadores int) int {
	partes := make([]int, trabajadores)
	var wg sync.WaitGroup
	for t := range trabajadores {
		wg.Go(func() {
			suma := 0
			for i := t; i < len(ns); i += trabajadores {
				suma += ns[i]
			}
			partes[t] = suma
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
	fmt.Println(Sumar([]int{1, 2, 3, 4, 5, 6, 7}, 3))
}
