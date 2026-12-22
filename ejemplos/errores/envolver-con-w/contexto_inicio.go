package main

import (
	"errors"
	"fmt"
)

var ErrPermiso = errors.New("sin permiso")

func leer(nombre string) error { return ErrPermiso }

func cargar(nombre string) error {
	return leer(nombre)
}

func main() {
	err := cargar("ajustes.json")
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrPermiso))
}
