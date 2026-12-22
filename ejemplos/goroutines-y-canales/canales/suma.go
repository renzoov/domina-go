package main

import "fmt"

func doble(n int, salida chan int) {
	salida <- n * 2
}

func main() {
	salida := make(chan int)
	go doble(3, salida)
	go doble(4, salida)
	a := <-salida
	b := <-salida
	fmt.Println(a + b)
}
