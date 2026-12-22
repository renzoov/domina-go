package main

import "fmt"

func main() {
	const nombre = "La Esquina"
	const (
		iva          = 18
		maxProductos = 50
	)
	fmt.Println(nombre, iva, maxProductos)
}
