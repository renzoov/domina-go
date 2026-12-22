package main

import (
	"fmt"
	"slices"
)

func main() {
	notas := []int{12, 7, 15}
	hay := slices.Contains(notas, 15)
	minima := max(notas[1], 10)
	fmt.Println(hay, minima)
}
