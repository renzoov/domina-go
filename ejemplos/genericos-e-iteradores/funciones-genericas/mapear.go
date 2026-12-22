package main

import "fmt"

func transformar[A, B any](lista []A, f func(A) B) []B {
	salida := make([]B, 0, len(lista))
	for _, x := range lista {
		salida = append(salida, f(x))
	}
	return salida
}

func main() {
	largos := transformar([]string{"sol", "luna"}, func(s string) int { return len(s) })
	fmt.Println(largos)
}
