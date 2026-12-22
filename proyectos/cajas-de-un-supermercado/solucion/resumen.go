package main

// Resumen es lo que sabe la tienda al final del día.
type Resumen struct {
	Clientes  int
	Productos int
	PorCaja   map[int]int // clientes que atendió cada caja
}

// Resumir recoge todos los tickets y hace las cuentas.
func Resumir(tickets <-chan Ticket) Resumen {
	r := Resumen{PorCaja: map[int]int{}}
	for t := range tickets {
		r.Clientes++
		r.Productos += t.Productos
		r.PorCaja[t.Caja]++
	}
	return r
}

// Atender abre la tienda entera y espera a que acabe el día.
func Atender(clientes []Cliente, cajas int, cierre <-chan struct{}) Resumen {
	cola := HastaCerrar(Cola(clientes), cierre)
	return Resumir(Abrir(cajas, cola))
}
