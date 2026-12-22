package main

import (
	"fmt"
	"slices"
)

func pendientes(archivos []string, hechos map[string]bool) []string {
	var faltan []string
	for _, a := range archivos {
		if !hechos[a] {
			faltan = append(faltan, a)
		}
	}
	slices.Sort(faltan)
	return faltan
}

func main() {
	archivos := []string{"0003_indices.sql", "0001_clientes.sql", "0002_pedidos.sql"}
	fmt.Println(pendientes(archivos, map[string]bool{"0001_clientes.sql": true}))
	fmt.Println(archivos[0])
}
