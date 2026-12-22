package main

// Cola pone a los clientes en fila y la cierra detrás del último.
func Cola(clientes []Cliente) <-chan Cliente {
	// Paso 2: escribe aquí
	return nil
}

// Abrir pone a trabajar varias cajas con la misma cola. Cierra los tickets cuando acaban todas.
func Abrir(cajas int, cola <-chan Cliente) <-chan Ticket {
	// Paso 3: escribe aquí
	return nil
}

// HastaCerrar deja pasar a la gente de la cola hasta que se cierra «cierre».
func HastaCerrar(cola <-chan Cliente, cierre <-chan struct{}) <-chan Cliente {
	// Paso 5: escribe aquí
	return nil
}
