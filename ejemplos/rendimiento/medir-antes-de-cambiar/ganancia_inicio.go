package main

import "fmt"

func Ganancia(parte, veces float64) float64 {
	return veces
}

func main() {
	fmt.Printf("%.2f\n", Ganancia(0.05, 1000))
	fmt.Printf("%.2f\n", Ganancia(0.5, 2))
	fmt.Printf("%.2f\n", Ganancia(0.9, 10))
}
