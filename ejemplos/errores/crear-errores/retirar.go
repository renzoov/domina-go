package main

import (
	"errors"
	"fmt"
)

func retirar(saldo, monto int) (int, error) {
	if monto <= 0 {
		return saldo, errors.New("el monto debe ser positivo")
	}
	if monto > saldo {
		return saldo, fmt.Errorf("faltan %d para retirar %d", monto-saldo, monto)
	}
	return saldo - monto, nil
}

func main() {
	fmt.Println(retirar(100, 30))
	fmt.Println(retirar(100, 0))
	fmt.Println(retirar(100, 150))
}
