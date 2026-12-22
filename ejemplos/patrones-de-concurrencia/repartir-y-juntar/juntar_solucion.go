package main

import (
	"fmt"
	"sync"
)

func juntar(canales ...<-chan int) <-chan int {
	salida := make(chan int)
	var wg sync.WaitGroup
	for _, c := range canales {
		wg.Go(func() {
			for x := range c {
				salida <- x
			}
		})
	}
	go func() { wg.Wait(); close(salida) }()
	return salida
}

func de(ns ...int) <-chan int {
	c := make(chan int)
	go func() {
		defer close(c)
		for _, n := range ns {
			c <- n
		}
	}()
	return c
}

func main() {
	suma, n := 0, 0
	for x := range juntar(de(1, 2, 3), de(10, 20), de()) {
		suma += x
		n++
	}
	fmt.Println(n, suma)
}
