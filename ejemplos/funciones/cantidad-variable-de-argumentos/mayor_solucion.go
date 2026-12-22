package main

import "fmt"

func mayor(numeros ...int) int {
	m := numeros[0]
	for _, n := range numeros {
		if n > m {
			m = n
		}
	}
	return m
}

func main() {
	fmt.Println(mayor(4, 9, 2))
	fmt.Println(mayor(-5, -1, -8))
}
