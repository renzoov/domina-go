package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	puntos := map[string]int{"ana": 7, "beto": 9, "caro": 4}

	nombres := slices.Collect(maps.Keys(puntos))
	slices.SortFunc(nombres, func(a, b string) int {
		return cmp.Compare(puntos[b], puntos[a])
	})
	fmt.Println(nombres)
}
