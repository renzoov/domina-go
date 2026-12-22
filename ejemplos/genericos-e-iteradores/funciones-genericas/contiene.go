package main

import "fmt"

func filtrar[T any](lista []T, sirve func(T) bool) []T {
	var salida []T
	for _, x := range lista {
		if sirve(x) {
			salida = append(salida, x)
		}
	}
	return salida
}

func main() {
	pares := filtrar([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })
	cortas := filtrar([]string{"sol", "elefante"}, func(s string) bool { return len(s) < 5 })
	fmt.Println(pares, cortas)
}
