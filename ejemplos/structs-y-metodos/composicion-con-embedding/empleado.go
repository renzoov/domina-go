package main

import "fmt"

type Persona struct {
	Nombre string
	Edad   int
}

func (p Persona) Saludar() string { return "Soy " + p.Nombre }

type Empleado struct {
	Persona
	Puesto string
}

func main() {
	e := Empleado{Persona: Persona{"Ana", 31}, Puesto: "diseño"}
	fmt.Println(e.Nombre, e.Puesto)
	fmt.Println(e.Saludar())
	fmt.Printf("%+v\n", e)
}
