package main

import (
	"fmt"
	"sync"
)

func trabajar(n int, salida chan<- int) { salida <- n * n }

func main() {
	salida := make(chan int)
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Go(func() { trabajar(i, salida) })
	}
	go func() {
		wg.Wait()
		close(salida)
	}()
	suma := 0
	for v := range salida {
		suma += v
	}
	fmt.Println(suma)
}
