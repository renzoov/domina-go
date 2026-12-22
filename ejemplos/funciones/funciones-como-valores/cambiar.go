package main

import "fmt"

func cambiar(lista []int, f func(int) int) []int {
	var salida []int
	for _, n := range lista {
		salida = append(salida, f(n))
	}
	return salida
}

func doble(n int) int { return n * 2 }

func main() {
	n := []int{1, 2, 3}
	fmt.Println(cambiar(n, doble))
	fmt.Println(cambiar(n, func(x int) int { return x * x }))
}
