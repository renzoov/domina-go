package main

import (
	"fmt"
	"maps"
	"slices"
)

type Punto struct{ X, Y int }

func main() {
	fmt.Println(Punto{1, 2} == Punto{1, 2})                                 // structs simples
	fmt.Println(slices.Equal([]int{1, 2}, []int{1, 2}))                     // listas
	fmt.Println(maps.Equal(map[string]int{"a": 1}, map[string]int{"a": 1})) // mapas
}
