package main

import (
	"errors"
	"fmt"
)

type Cuenta struct {
	titular string
	saldo   int
	notas   map[string]int
}

func NuevaCuenta(titular string, inicial int) (*Cuenta, error) {
	if titular == "" {
		return nil, errors.New("falta el titular")
	}
	return &Cuenta{
		titular: titular,
		saldo:   inicial,
		notas:   map[string]int{},
	}, nil
}

func main() {
	c, err := NuevaCuenta("Ana", 50)
	fmt.Println(c.titular, c.saldo, err)

	_, err = NuevaCuenta("", 50)
	fmt.Println(err)
}
