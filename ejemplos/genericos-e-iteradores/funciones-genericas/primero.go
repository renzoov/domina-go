package main

import "fmt"

func primero[T any](lista []T) T {
	return lista[0]
}

func main() {
	fmt.Println(primero([]int{7, 8})+1, primero([]string{"a", "b"})+"!")
}
