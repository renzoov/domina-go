package main

import "fmt"

var tienda = "La Esquina" // todo el paquete

func main() {
	producto := "pan" // toda la función
	if producto != "" {
		precio := 120 // solo aquí
		fmt.Println(tienda, producto, precio)
	}
}
