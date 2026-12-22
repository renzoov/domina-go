package main

import "fmt"

func main() {
	precios := []int{350, 120, 275}
	total := 0
	for _, p := range precios {
		total += p
	}
	fmt.Println("Total:", total)
}
