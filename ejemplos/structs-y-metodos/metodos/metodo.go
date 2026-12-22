package main

import "fmt"

type Perro struct{ Nombre string }

func (p Perro) Ladrar() string { return p.Nombre + ": ¡guau!" }

func main() {
	fmt.Println(Perro{"Rex"}.Ladrar())
}
