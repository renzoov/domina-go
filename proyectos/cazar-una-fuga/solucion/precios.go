package main

import "sync"

// Precios recuerda lo que ya preguntó. Pedir es lento: sale a la red.
type Precios struct {
	mu    sync.Mutex
	sabe  map[string]int
	Pedir func(producto string) int
}

func NuevosPrecios(pedir func(string) int) *Precios {
	return &Precios{sabe: map[string]int{}, Pedir: pedir}
}

// Dar da el precio de un producto. Solo lo pide si no lo sabe.
func (p *Precios) Dar(producto string) int {
	p.mu.Lock()
	precio, ok := p.sabe[producto]
	p.mu.Unlock()
	if ok {
		return precio
	}
	precio = p.Pedir(producto) // sin el candado: los demás pueden seguir
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sabe[producto] = precio
	return precio
}
