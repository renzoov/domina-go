package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	edades := map[string]int{"Leo": 25, "Ana": 30}
	//<
	for _, n := range slices.Sorted(maps.Keys(edades)) {
		fmt.Println(n, edades[n])
	}
	//>
}
