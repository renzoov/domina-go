package main

import "fmt"

type Numero interface{ ~int | ~float64 }

func sumar[T Numero](lista ...T) T {
	var total T
	for _, x := range lista {
		total += x
	}
	return total
}

func main() {
	fmt.Println(sumar(1, 2, 3), sumar(0.5, 0.25))
}
