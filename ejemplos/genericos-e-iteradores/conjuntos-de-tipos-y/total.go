package main

import "fmt"

type Numero interface {
	~int | ~int64 | ~float64
}

func Suma[T Numero](lista []T) T {
	var total T
	for _, x := range lista {
		total += x
	}
	return total
}

type Soles float64

func main() {
	fmt.Println(Suma([]int{1, 2, 3}))
	fmt.Println(Suma([]Soles{10.5, 4.5}))
}
