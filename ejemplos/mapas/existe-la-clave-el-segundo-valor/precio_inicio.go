package main

import "fmt"

func buscar(precios map[string]int, nombre string) string {
	return fmt.Sprint(nombre, " cuesta ", precios[nombre])
}

func main() {
	precios := map[string]int{"pan": 120, "agua": 0}
	fmt.Println(buscar(precios, "pan"))
	fmt.Println(buscar(precios, "agua"))
	fmt.Println(buscar(precios, "leche"))
}
