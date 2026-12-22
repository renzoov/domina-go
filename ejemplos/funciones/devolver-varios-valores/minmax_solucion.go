package main

import "fmt"

func ordenar(a, b int) (int, int) {
	if a > b {
		return b, a
	}
	return a, b
}

func main() {
	fmt.Println(ordenar(3, 8))
	fmt.Println(ordenar(9, 2))
}
