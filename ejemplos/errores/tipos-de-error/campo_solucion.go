package main

import (
	"errors"
	"fmt"
)

type ErrCampo struct {
	Campo  string
	Motivo string
}

func (e *ErrCampo) Error() string { return e.Campo + ": " + e.Motivo }

func registrar() error {
	return fmt.Errorf("registrar: %w", &ErrCampo{"correo", "falta la @"})
}

func main() {
	err := registrar()
	if e, ok := errors.AsType[*ErrCampo](err); ok {
		fmt.Println("revisa:", e.Campo)
	}
}
