package main

import "fmt"

func pares(n int, salida chan<- int) {
	// Envía los pares y cierra al terminar
}

func main() {
	canal := make(chan int, 10)
	pares(8, canal)
	fmt.Println("enviados:", len(canal))
	// for v := range canal { fmt.Println(v) }
}
