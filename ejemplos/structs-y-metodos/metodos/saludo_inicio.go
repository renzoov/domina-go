package main

import "fmt"

type Persona struct{ Nombre string }

// Escribe aquí el método Saludar

func main() {
	fmt.Println(Persona{"Ana"}.Saludar())
	fmt.Println(Persona{"Beto"}.Saludar())
}
