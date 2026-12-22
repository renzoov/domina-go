package main

import "fmt"

func sumar(a, b int, salida chan int) {
	// Envía a + b por el canal
}

func main() {
	salida := make(chan int)
	go sumar(20, 22, salida)
	total := 0 // Recibe el total del canal
	fmt.Println("total:", total)
}
