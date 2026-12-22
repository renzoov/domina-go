package main

import "fmt"

func generar(n int) <-chan int {
	c := make(chan int)
	go func() {
		defer close(c)
		for i := range n {
			c <- i
		}
	}()
	return c
}

func doblar(e <-chan int) <-chan int {
	c := make(chan int)
	go func() {
		defer close(c)
		for x := range e {
			c <- x * 2
		}
	}()
	return c
}

func main() {
	for x := range doblar(doblar(generar(3))) {
		fmt.Print(x, " ")
	}
}
