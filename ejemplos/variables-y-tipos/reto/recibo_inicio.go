package main

import "fmt"

const iva = 18

func main() {
	precio, cantidad := 1250, 3

	subtotal := 0
	impuesto := 0
	total := 0

	fmt.Printf("Subtotal: %d.%02d\n", subtotal/100, subtotal%100)
	fmt.Printf("Impuesto: %d.%02d\n", impuesto/100, impuesto%100)
	fmt.Printf("Total: %d.%02d\n", total/100, total%100)
}
