package main

import "fmt"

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
	fmt.Println("revisa:", err)
}
