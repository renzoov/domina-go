package main

import "fmt"

func main() {
	tienda := Nuevo()
	tienda.Agregar("café", 450, 5)
	tienda.Agregar("té", 320, 3)
	tienda.Agregar("pan", 110, 4)

	cobrado, err := tienda.Atender([]Pedido{{"café", 2}, {"leche", 1}, {"té", 2}, {"pan", 9}})
	fmt.Printf("Cobrado: %.2f €\n", float64(cobrado)/100)
	fmt.Println("Fallos:", err)
	fmt.Println("Quedan pocos:", tienda.Pocos(2))
	fmt.Println(tienda.Resumen())
}
