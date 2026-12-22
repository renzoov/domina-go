package main

import (
	"errors"
	"fmt"
)

var ErrPermiso = errors.New("sin permiso")

func leer(nombre string) error { return ErrPermiso }

func cargar(nombre string) error {
	if err := leer(nombre); err != nil {
		return fmt.Errorf("cargar %s: %w", nombre, err)
	}
	return nil
}

func main() {
	err := cargar("ajustes.json")
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrPermiso))
}
