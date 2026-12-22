package main

import "fmt"

type Animal struct{ Nombre string }

func (a Animal) Hablar() string { return a.Nombre + " hace ruido" }

type Perro struct {
	Animal
	Raza string
}

func main() {
	p := Perro{Animal{"Rex"}, "boxer"}
	fmt.Println(p.Nombre, p.Animal.Nombre)
	fmt.Println(p.Hablar())
}
