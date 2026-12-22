package main

import "fmt"

type Numero interface {
	~int | ~float64
}

type Grados float64

func promedio[T Numero](lista []T) float64 {
	var total T
	for _, x := range lista {
		total += x
	}
	return float64(total) / float64(len(lista))
}

func main() {
	fmt.Println(promedio([]int{1, 2}))
	fmt.Println(promedio([]Grados{20.5, 21.5}))
}
