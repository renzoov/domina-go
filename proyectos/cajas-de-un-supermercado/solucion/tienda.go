package main

import "sync"

// Cola pone a los clientes en fila y la cierra detrás del último.
func Cola(clientes []Cliente) <-chan Cliente {
	cola := make(chan Cliente)
	go func() {
		defer close(cola)
		for _, c := range clientes {
			cola <- c
		}
	}()
	return cola
}

// Abrir pone a trabajar varias cajas con la misma cola. Cierra los tickets cuando acaban todas.
func Abrir(cajas int, cola <-chan Cliente) <-chan Ticket {
	tickets := make(chan Ticket)
	var wg sync.WaitGroup
	for i := range cajas {
		wg.Go(func() { Caja(i+1, cola, tickets) })
	}
	go func() {
		wg.Wait()
		close(tickets)
	}()
	return tickets
}

// HastaCerrar deja pasar a la gente de la cola hasta que se cierra «cierre».
func HastaCerrar(cola <-chan Cliente, cierre <-chan struct{}) <-chan Cliente {
	pasan := make(chan Cliente)
	go func() {
		defer close(pasan)
		for {
			select {
			case <-cierre:
				return
			case c, ok := <-cola:
				if !ok {
					return
				}
				select {
				case pasan <- c:
				case <-cierre:
					return
				}
			}
		}
	}()
	return pasan
}
