package main

import "fmt"

func pendientes(archivos []string, hechos map[string]bool) []string {
	return archivos
}

func main() {
	archivos := []string{"0003_indices.sql", "0001_clientes.sql", "0002_pedidos.sql"}
	fmt.Println(pendientes(archivos, map[string]bool{"0001_clientes.sql": true}))
	fmt.Println(archivos[0])
}
