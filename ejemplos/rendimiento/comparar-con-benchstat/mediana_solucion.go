package main

import (
	"fmt"
	"slices"
)

func Mediana(ms []float64) float64 {
	o := slices.Sorted(slices.Values(ms))
	m := len(o) / 2
	if len(o)%2 == 0 {
		return (o[m-1] + o[m]) / 2
	}
	return o[m]
}

func main() {
	ms := []float64{12, 11, 95, 12.5, 11.5}
	fmt.Println(Mediana(ms), ms)
	fmt.Println(Mediana([]float64{4, 1, 3, 2}))
}
