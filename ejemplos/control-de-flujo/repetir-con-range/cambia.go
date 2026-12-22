package main

import "fmt"

func main() {
	precios := []int{10, 20, 30}
	for i := range precios {
		precios[i] *= 2
	}
	fmt.Println(precios)
}
