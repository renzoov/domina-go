package main

import (
	"errors"
	"fmt"
)

type Producto struct {
	Nombre string
	Precio int
}

func NuevoProducto(nombre string, precio int) (*Producto, error) {
	if precio <= 0 {
		return nil, errors.New("precio inválido")
	}
	return &Producto{nombre, precio}, nil
}

func main() {
	p, err := NuevoProducto("pan", 120)
	fmt.Println(p.Nombre, err)
	p, err = NuevoProducto("aire", -1)
	fmt.Println(p == nil, err)
}
