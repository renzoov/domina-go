package main

// Resumen es lo que sabe la tienda al final del día.
type Resumen struct {
	Clientes  int
	Productos int
	PorCaja   map[int]int // clientes que atendió cada caja
}

// Resumir recoge todos los tickets y hace las cuentas.
func Resumir(tickets <-chan Ticket) Resumen {
	// Paso 4: escribe aquí
	return Resumen{}
}

// Atender abre la tienda entera y espera a que acabe el día.
func Atender(clientes []Cliente, cajas int, cierre <-chan struct{}) Resumen {
	// Paso 6: escribe aquí
	return Resumen{}
}
