package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	edades := map[string]int{"caro": 45, "ana": 31, "beto": 27}

	for _, nombre := range slices.Sorted(maps.Keys(edades)) {
		fmt.Println(nombre, edades[nombre])
	}
}
