package main

import "fmt"

func pares(n int, salida chan<- int) {
	defer close(salida)
	for v := 2; v <= n; v += 2 {
		salida <- v
	}
}

func main() {
	canal := make(chan int, 10)
	pares(8, canal)
	fmt.Println("enviados:", len(canal))
	for v := range canal {
		fmt.Println(v)
	}
}
