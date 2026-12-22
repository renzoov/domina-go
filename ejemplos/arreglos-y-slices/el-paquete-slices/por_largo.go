package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	palabras := []string{"manzana", "uva", "kiwi"}
	slices.SortFunc(palabras, func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	})
	fmt.Println(palabras)
}
