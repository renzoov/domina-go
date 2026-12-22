package main

import (
	"errors"
	"fmt"
)

func descargar() error { return errors.New("sin red") }

func bajarFoto(id int) error {
	if err := descargar(); err != nil {
		return fmt.Errorf("bajar foto %d: %w", id, err)
	}
	return nil
}

func abrirPerfil(nombre string) error {
	if err := bajarFoto(7); err != nil {
		return fmt.Errorf("abrir perfil de %s: %w", nombre, err)
	}
	return nil
}

func main() {
	err := abrirPerfil("ana")
	fmt.Println(err)
	fmt.Println(errors.Unwrap(err))
}
