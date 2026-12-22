package main

import "fmt"

func Sumar(ns []float32) float32 {
	var r [4]float32 // el «registro»
	i := 0
	for ; i+4 <= len(ns); i += 4 {
		for c := range r {
			r[c] += ns[i+c]
		}
	}
	total := r[0] + r[1] + r[2] + r[3]
	for _, x := range ns[i:] {
		total += x
	}
	return total
}

func main() {
	fmt.Println(Sumar([]float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}), Sumar([]float32{1}), Sumar(nil))
}
