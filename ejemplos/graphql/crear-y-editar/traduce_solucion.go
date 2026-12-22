package main

import (
	"errors"
	"fmt"
)

var (
	ErrPrecio = errors.New("el precio debe ser mayor que cero")
	ErrExiste = errors.New("ese libro ya existe")
)

type Fallo struct{ Mensaje, Codigo string }

func presentar(err error) Fallo {
	switch {
	case errors.Is(err, ErrPrecio):
		return Fallo{ErrPrecio.Error(), "PRECIO"}
	case errors.Is(err, ErrExiste):
		return Fallo{ErrExiste.Error(), "EXISTE"}
	}
	return Fallo{"algo ha fallado", "INTERNO"}
}

func main() {
	fmt.Println(presentar(fmt.Errorf("crear: %w", ErrPrecio)))
	fmt.Println(presentar(ErrExiste))
	fmt.Println(presentar(errors.New("pq: relation libros does not exist")))
}
