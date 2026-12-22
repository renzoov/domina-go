package main

import "fmt"

func procesar(n int) {
	fmt.Println("abre", n)
	defer fmt.Println("cierra", n)
}

func main() {
	for i := range 2 {
		procesar(i)
	}
}
