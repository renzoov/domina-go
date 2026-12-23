package main

import "unicode/utf8"

// Filtrar da los que cumplen la condición.
func Filtrar[T any](lista []T, cumple func(T) bool) []T {
	var salen []T
	for _, x := range lista {
		if cumple(x) {
			salen = append(salen, x)
		}
	}
	return salen
}

// Convertir cambia cada elemento por otro.
func Convertir[A, B any](lista []A, cambia func(A) B) []B {
	var salen []B
	for _, x := range lista {
		salen = append(salen, cambia(x))
	}
	return salen
}

// Caros da los pedidos que llegan a una cantidad.
func Caros(ps []Pedido, desde int) []Pedido {
	return Filtrar(ps, func(p Pedido) bool { return p.Total >= desde })
}

// Cortos da los nombres que caben en unas letras.
func Cortos(nombres []string, letras int) []string {
	return Filtrar(nombres, func(n string) bool { return utf8.RuneCountInString(n) <= letras })
}

// Totales da lo que cuesta cada pedido.
func Totales(ps []Pedido) []int {
	return Convertir(ps, func(p Pedido) int { return p.Total })
}

// Clientes da de quién es cada pedido.
func Clientes(ps []Pedido) []string {
	return Convertir(ps, func(p Pedido) string { return p.Cliente })
}
