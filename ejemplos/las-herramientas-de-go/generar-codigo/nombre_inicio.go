package main

import "fmt"

type Dia int

const (
	Lunes Dia = iota
	Martes
	Miercoles
)

// Añade el método String

func main() {
	fmt.Println(Martes, Miercoles)
}
