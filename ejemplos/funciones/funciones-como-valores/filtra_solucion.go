package main

import "fmt"

func filtrar(numeros []int, cumple func(int) bool) []int {
	var salida []int

	for _, n := range numeros {
		if cumple(n) {
			salida = append(salida, n)
		}
	}

	return salida
}

func main() {
	n := []int{3, 8, 12, 5, 20}
	fmt.Println(filtrar(n, func(x int) bool { return x > 7 }))
	fmt.Println(filtrar(n, func(x int) bool { return x%2 == 1 }))
}
