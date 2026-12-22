package main

import (
	"fmt"
	"slices"
)

func main() {
	original := []string{"a", "b", "c"}
	copia := slices.Clone(original)
	copia[0] = "X"
	fmt.Println(original, copia)
}
