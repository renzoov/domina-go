package main

import "fmt"

func aPorcentaje[T ~int | ~float64](parte, todo T) float64 {
	return float64(parte) * 100 / float64(todo)
}

func main() {
	fmt.Println(aPorcentaje(1, 4), aPorcentaje(2.5, 5.0))
}
