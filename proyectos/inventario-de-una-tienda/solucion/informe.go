package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Pocos da, por orden alfabético, los productos con menos unidades que el mínimo.
func (a *Almacen) Pocos(minimo int) []string {
	var avisos []string
	for nombre, p := range a.productos {
		if p.Unidades < minimo {
			avisos = append(avisos, nombre)
		}
	}
	slices.Sort(avisos)
	return avisos
}

// Resumen escribe una línea por producto, por orden alfabético, y el total.
func (a *Almacen) Resumen() string {
	var b strings.Builder
	total := 0
	for _, nombre := range slices.Sorted(maps.Keys(a.productos)) {
		p := a.productos[nombre]
		fmt.Fprintf(&b, "%s: %d = %.2f €\n", nombre, p.Unidades, float64(p.Valor())/100)
		total += p.Valor()
	}
	fmt.Fprintf(&b, "Total: %.2f €", float64(total)/100)
	return b.String()
}
