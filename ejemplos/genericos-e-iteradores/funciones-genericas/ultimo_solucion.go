package main

import "fmt"

func ultimo[T any](lista []T) T {
	return lista[len(lista)-1]
}

func main() {
	fmt.Println(ultimo([]int{1, 2, 3}))
	fmt.Println(ultimo([]string{"a", "z"}))
}
