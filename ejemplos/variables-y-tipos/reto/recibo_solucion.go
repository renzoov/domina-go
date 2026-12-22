package main

import "fmt"

const iva = 18

func main() {
	precio, cantidad := 1250, 3

	subtotal := precio * cantidad
	impuesto := subtotal * iva / 100
	total := subtotal + impuesto

	fmt.Printf("Subtotal: %d.%02d\n", subtotal/100, subtotal%100)
	fmt.Printf("Impuesto: %d.%02d\n", impuesto/100, impuesto%100)
	fmt.Printf("Total: %d.%02d\n", total/100, total%100)
}
