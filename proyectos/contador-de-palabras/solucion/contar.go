package main

import (
	"cmp"
	"maps"
	"slices"
)

// Contar dice cuántas veces sale cada palabra.
func Contar(palabras []string) map[string]int {
	cuenta := map[string]int{}
	for _, p := range palabras {
		cuenta[p]++
	}
	return cuenta
}

// Quitar borra de la cuenta las palabras que no interesan.
func Quitar(cuenta map[string]int, sobran []string) {
	for _, p := range sobran {
		delete(cuenta, p)
	}
}

// Ordenar da las palabras de más a menos veces. Si empatan, por orden alfabético.
func Ordenar(cuenta map[string]int) []string {
	lista := slices.Sorted(maps.Keys(cuenta))
	slices.SortStableFunc(lista, func(a, b string) int {
		return cmp.Compare(cuenta[b], cuenta[a])
	})
	return lista
}
