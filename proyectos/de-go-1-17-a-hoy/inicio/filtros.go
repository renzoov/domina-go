package main

import "unicode/utf8"

// Caros da los pedidos que llegan a una cantidad.
func Caros(ps []Pedido, desde int) []Pedido {
	var salen []Pedido
	for _, p := range ps {
		if p.Total >= desde {
			salen = append(salen, p)
		}
	}
	return salen
}

// Cortos da los nombres que caben en unas letras.
func Cortos(nombres []string, letras int) []string {
	var salen []string
	for _, n := range nombres {
		if utf8.RuneCountInString(n) <= letras {
			salen = append(salen, n)
		}
	}
	return salen
}

// Totales da lo que cuesta cada pedido.
func Totales(ps []Pedido) []int {
	var salen []int
	for _, p := range ps {
		salen = append(salen, p.Total)
	}
	return salen
}

// Clientes da de quién es cada pedido.
func Clientes(ps []Pedido) []string {
	var salen []string
	for _, p := range ps {
		salen = append(salen, p.Cliente)
	}
	return salen
}
