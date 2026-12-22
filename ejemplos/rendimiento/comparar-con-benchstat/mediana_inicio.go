package main

import "fmt"

func Mediana(ms []float64) float64 {
	t := 0.0
	for _, m := range ms {
		t += m
	}
	return t / float64(len(ms))
}

func main() {
	ms := []float64{12, 11, 95, 12.5, 11.5}
	fmt.Println(Mediana(ms), ms)
	fmt.Println(Mediana([]float64{4, 1, 3, 2}))
}
