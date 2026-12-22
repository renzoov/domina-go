package main

import "time"

// Lo que tarda una caja en pasar un producto.
const porProducto = 2 * time.Millisecond

// Cliente llega a la fila con sus productos.
type Cliente struct {
	Nombre    string
	Productos int
}

// Ticket dice qué caja cobró a quién.
type Ticket struct {
	Caja int
	Cliente
}

// Caja atiende a la gente de la cola, uno a uno, hasta que la cola se cierra.
func Caja(numero int, cola <-chan Cliente, tickets chan<- Ticket) {
	// Paso 1: escribe aquí
}
