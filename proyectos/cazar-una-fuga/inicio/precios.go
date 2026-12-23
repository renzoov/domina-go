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
	defer p.mu.Unlock()
	precio, ok := p.sabe[producto]
	if !ok {
		precio = p.Pedir(producto)
		p.sabe[producto] = precio
	}
	return precio
}
