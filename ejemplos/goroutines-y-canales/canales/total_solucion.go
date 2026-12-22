package main

import "fmt"

func sumar(a, b int, salida chan int) {
	salida <- a + b
}

func main() {
	salida := make(chan int)
	go sumar(20, 22, salida)
	total := <-salida
	fmt.Println("total:", total)
}
