package main

import (
	"cmp"
	"fmt"
	"slices"
)

var tabla = map[int]string{3: "Jorge", 7: "Julio"}

func consultar(ids []int) map[int]string { // simula WHERE id IN (…)
	fmt.Println("consulta:", ids)
	r := map[int]string{}
	for _, id := range ids {
		if n, ok := tabla[id]; ok {
			r[id] = n
		}
	}
	return r
}

func autores(ids []int) []string {
	unicos := slices.Compact(slices.Sorted(slices.Values(ids)))
	encontrados := consultar(unicos)
	r := make([]string, len(ids))
	for i, id := range ids {
		r[i] = cmp.Or(encontrados[id], "¿?")
	}
	return r
}

func main() {
	fmt.Println(autores([]int{7, 3, 9, 7}))
}
