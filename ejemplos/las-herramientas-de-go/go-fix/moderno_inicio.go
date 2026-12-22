package main

import "fmt"

func main() {
	notas := []int{12, 7, 15}
	hay := false
	for _, n := range notas {
		if n == 15 {
			hay = true
			break
		}
	}
	minima := notas[1]
	if minima < 10 {
		minima = 10
	}
	fmt.Println(hay, minima)
}
