package main

import "fmt"

type Hub struct{ recibidos []string }

func (h *Hub) Repartir(t string) { h.recibidos = append(h.recibidos, t) }

type Bus struct{ copias []func(string) }

func (b *Bus) Suscribir(f func(string)) {
}

func (b *Bus) Publicar(t string) {
}

func main() {
	var bus Bus
	a, b := &Hub{}, &Hub{}
	bus.Suscribir(a.Repartir)
	bus.Suscribir(b.Repartir)
	bus.Publicar("hola")
	fmt.Println(a.recibidos, b.recibidos)
}
