package main

import (
	"fmt"
	"slices"
)

func altos(valores []float64, tope float64) []float64 {
	r := make([]float64, len(valores))
	mayor := slices.Max(valores)
	for i, v := range valores {
		r[i] = v / mayor * tope
	}
	return r
}

func main() {
	fmt.Println(altos([]float64{50, 100, 25}, 40))
}
