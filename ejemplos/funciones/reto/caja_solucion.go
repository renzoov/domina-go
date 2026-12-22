package main

import (
	"errors"
	"fmt"
)

func abrirCaja() func(int) (int, error) {
	total := 0
	return func(monto int) (int, error) {
		if monto <= 0 {
			return total, errors.New("monto inválido")
		}
		total += monto
		return total, nil
	}
}

func main() {
	cobrar := abrirCaja()
	defer fmt.Println("caja cerrada")

	fmt.Println(cobrar(200))
	fmt.Println(cobrar(-5))
	fmt.Println(cobrar(50))
}
