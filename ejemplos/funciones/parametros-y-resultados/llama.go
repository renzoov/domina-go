package main

import "fmt"

func precioFinal(precio, descuento int) int {
	rebaja := precio * descuento / 100
	return precio - rebaja
}

func main() {
	camisa := 80
	total := precioFinal(camisa, 25)
	fmt.Println("Pagas", total)
}
