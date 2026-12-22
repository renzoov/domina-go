package main

import "fmt"

func main() {
	precios := []int{10, 20}
	for _, p := range precios {
		p = p * 2
	}
	fmt.Println(precios)
}
