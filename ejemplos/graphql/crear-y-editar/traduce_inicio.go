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
	return Fallo{err.Error(), ""}
}

func main() {
	fmt.Println(presentar(fmt.Errorf("crear: %w", ErrPrecio)))
	fmt.Println(presentar(ErrExiste))
	fmt.Println(presentar(errors.New("pq: relation libros does not exist")))
}
