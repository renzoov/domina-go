package main

import "fmt"

func main() {
	nombres := []string{"pan", "café", "queso"}
	precios := []float64{1.5, 12, 103.25}
	for i, n := range nombres {
		fmt.Printf("%-8s%7.2f\n", n, precios[i])
	}
}
