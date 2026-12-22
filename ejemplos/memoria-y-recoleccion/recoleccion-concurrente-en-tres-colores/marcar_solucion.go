package main

import (
	"fmt"
	"maps"
	"slices"
)

func Marcar(apunta map[string][]string, raices ...string) []string {
	vistos := map[string]bool{}
	grises := slices.Clone(raices)
	for len(grises) > 0 {
		n := grises[0]
		grises = grises[1:]
		if vistos[n] {
			continue
		}
		vistos[n] = true
		grises = append(grises, apunta[n]...)
	}
	return slices.Sorted(maps.Keys(vistos))
}

func main() {
	m := map[string][]string{"A": {"C"}, "B": {"C", "D"}, "D": {"B"}, "X": {"Y"}, "Y": {"X"}}
	fmt.Println(Marcar(m, "A"))
	fmt.Println(Marcar(m, "A", "B"))
}
