package main

import (
	"errors"
	"fmt"
)

var ErrSinCliente = errors.New("falta el cliente")

// ErrorDeTotal dice qué cantidad está mal.
type ErrorDeTotal struct{ Total int }

func (e *ErrorDeTotal) Error() string { return fmt.Sprintf("el total %d no vale", e.Total) }

// Revisar comprueba el pedido número n.
func Revisar(n int, p Pedido) error {
	if p.Cliente == "" {
		return fmt.Errorf("pedido %d: %w", n, ErrSinCliente)
	}
	if p.Total <= 0 {
		return fmt.Errorf("pedido %d: %w", n, &ErrorDeTotal{p.Total})
	}
	return nil
}

// Explicar dice qué hacer con un error de Revisar.
func Explicar(err error) string {
	if errors.Is(err, ErrSinCliente) {
		return "Escribe un nombre"
	}
	if e, ok := errors.AsType[*ErrorDeTotal](err); ok {
		return fmt.Sprintf("Cambia el %d por un número mayor que cero", e.Total)
	}
	return "No sé qué ha pasado"
}
