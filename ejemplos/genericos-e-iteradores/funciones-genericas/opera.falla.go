package main

import "fmt"

func repetir[T any](x T, n int) []T {
	var salida []T
	for range n {
		salida = append(salida, x)
	}
	return salida
}

func sumar[T any](a, b T) T {
	return a + b
}

func main() {
	fmt.Println(repetir("x", 2), sumar(1, 2))
}
