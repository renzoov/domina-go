package main

import "fmt"

func posicion[T comparable](lista []T, busca T) int {
	for i, x := range lista {
		if x == busca {
			return i
		}
	}
	return -1
}

func main() {
	fmt.Println(posicion([]string{"a", "b"}, "b"))
	fmt.Println(posicion([]int{4, 5}, 9))
}
