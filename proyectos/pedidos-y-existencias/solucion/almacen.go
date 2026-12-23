package main

import (
	"errors"
	"sync"
)

var (
	ErrNoExiste = errors.New("no vendemos ese producto")
	ErrNoHay    = errors.New("no quedan tantas unidades")
)

type Almacen struct {
	mu      sync.Mutex
	quedan  map[string]int
	hechos  map[string]int           // lo que quedaba tras cada pedido ya reservado
	atentos map[chan struct{}]string // quien vigila, y qué producto
}

func NuevoAlmacen(quedan map[string]int) *Almacen {
	return &Almacen{quedan: quedan, hechos: map[string]int{}, atentos: map[chan struct{}]string{}}
}

// Reservar aparta unidades y da cuántas quedan. Si el pedido ya se reservó, no aparta nada
// y da lo mismo que la primera vez.
func (a *Almacen) Reservar(pedido, producto string, cantidad int) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if n, ok := a.hechos[pedido]; ok {
		return n, nil
	}
	n, ok := a.quedan[producto]
	if !ok {
		return 0, ErrNoExiste
	}
	if n < cantidad {
		return 0, ErrNoHay
	}
	n -= cantidad
	a.quedan[producto], a.hechos[pedido] = n, n
	a.avisar(producto)
	return n, nil
}

// Quedan dice cuántas unidades hay.
func (a *Almacen) Quedan(producto string) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n, ok := a.quedan[producto]
	if !ok {
		return 0, ErrNoExiste
	}
	return n, nil
}

// avisar despierta a quien vigila un producto. Hay que llamarla con el candado cogido.
func (a *Almacen) avisar(producto string) {
	for c, suyo := range a.atentos {
		if suyo == producto {
			select {
			case c <- struct{}{}:
			default: // ya tenía un aviso pendiente
			}
		}
	}
}

// Atender da un canal que avisa cuando cambia un producto, y una función para dejar de vigilar.
func (a *Almacen) Atender(producto string) (cambios <-chan struct{}, dejar func()) {
	c := make(chan struct{}, 1)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.atentos[c] = producto
	return c, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.atentos, c)
	}
}
