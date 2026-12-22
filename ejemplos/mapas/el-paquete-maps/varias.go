package main

import (
	"fmt"
	"maps"
)

func main() {
	a := map[string]int{"pan": 3, "té": 0, "café": 8}
	b := maps.Clone(a)

	maps.DeleteFunc(b, func(nombre string, n int) bool {
		return n == 0
	})
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(maps.Equal(a, b))
}
