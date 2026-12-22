package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	precios := map[string]int{"pan": 120, "jugo": 275, "café": 350}

	for _, nombre := range slices.Sorted(maps.Keys(precios)) {
		fmt.Println(nombre, precios[nombre])
	}
}
