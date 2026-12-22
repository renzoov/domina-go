package main

import "fmt"

type Producto struct {
	Nombre string
	Precio int
}

func NuevoProducto(nombre string, precio int) (*Producto, error) {
	return &Producto{nombre, precio}, nil
}

func main() {
	p, err := NuevoProducto("pan", 120)
	fmt.Println(p.Nombre, err)
	p, err = NuevoProducto("aire", -1)
	fmt.Println(p == nil, err)
}
