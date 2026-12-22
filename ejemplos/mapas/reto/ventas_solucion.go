package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type Venta struct {
	Producto string
	Unidades int
}

func main() {
	ventas := []Venta{{"pan", 3}, {"café", 5}, {"pan", 4}, {"té", 5}}

	total := map[string]int{}
	for _, v := range ventas {
		total[v.Producto] += v.Unidades
	}

	nombres := slices.Sorted(maps.Keys(total))
	slices.SortStableFunc(nombres, func(a, b string) int {
		return cmp.Compare(total[b], total[a])
	})

	for _, n := range nombres {
		fmt.Println(n, total[n])
	}
}
