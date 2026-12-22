package main

import "fmt"

type Producto struct {
	Nombre string
	Precio int
}

func main() {
	p := Producto{Nombre: "Café", Precio: 350}
	fmt.Println(p.Nombre, p.Precio)
}
