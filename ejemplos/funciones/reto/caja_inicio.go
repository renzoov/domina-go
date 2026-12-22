package main

import (
	"errors"
	"fmt"
)

func abrirCaja() func(int) (int, error) {
	return func(monto int) (int, error) {
		return 0, nil
	}
}

func main() {
	cobrar := abrirCaja()
	defer fmt.Println("caja cerrada")

	fmt.Println(cobrar(200))
	fmt.Println(cobrar(-5))
	fmt.Println(cobrar(50))
	_ = errors.New
}
