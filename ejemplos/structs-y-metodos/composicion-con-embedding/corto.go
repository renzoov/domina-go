package main

import "fmt"

type Persona struct{ Nombre string }

type Empleado struct {
	Persona
	Puesto string
}

func main() {
	e := Empleado{Nombre: "Ana", Puesto: "diseño"}
	fmt.Println(e.Nombre, e.Persona.Nombre)
}
