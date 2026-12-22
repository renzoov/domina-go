package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3, 4}

	copia := slices.Clone(a[1:3])
	copia[0] = 99

	tope := a[:2:2]
	tope = append(tope, 77)

	fmt.Println(a)
	fmt.Println(copia, tope)
}
