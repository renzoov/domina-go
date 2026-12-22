package main

import (
	"errors"
	"fmt"
)

type ErrSaldo struct {
	Falta int
}

func (e *ErrSaldo) Error() string {
	return fmt.Sprintf("saldo insuficiente: faltan %d", e.Falta)
}

func pagar(saldo, precio int) error {
	if precio > saldo {
		return fmt.Errorf("pagar: %w", &ErrSaldo{precio - saldo})
	}
	return nil
}

func main() {
	err := pagar(30, 100)
	fmt.Println(err)

	if e, ok := errors.AsType[*ErrSaldo](err); ok {
		fmt.Println("Recarga al menos", e.Falta)
	}
}
