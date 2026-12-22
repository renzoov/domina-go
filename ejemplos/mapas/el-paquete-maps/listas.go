package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"pan": 3, "té": 5, "café": 8}

	fmt.Println(slices.Sorted(maps.Keys(stock)))
	fmt.Println(slices.Max(slices.Collect(maps.Values(stock))))
}
