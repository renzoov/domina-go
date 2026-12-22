package main

import "fmt"

func productor(c chan<- int) {
	defer close(c)
	for i := range 3 {
		c <- i
	}
}

func espia(salir <-chan bool) { <-salir }

func main() {
	c, salir := make(chan int), make(chan bool)
	go productor(c)
	go espia(salir)
	total := 0
	for v := range c {
		total += v
	}
	fmt.Println(total)
}
