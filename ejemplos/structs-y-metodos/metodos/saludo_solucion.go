package main

import "fmt"

type Persona struct{ Nombre string }

func (p Persona) Saludar() string {
	return "Hola, soy " + p.Nombre
}

func main() {
	fmt.Println(Persona{"Ana"}.Saludar())
	fmt.Println(Persona{"Beto"}.Saludar())
}
