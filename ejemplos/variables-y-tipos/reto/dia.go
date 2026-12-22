package main

import "fmt"

type Dia int

const (
	Lunes Dia = iota + 1
	Martes
	Miercoles
)

func main() {
	hoy := Martes
	hoy++
	fmt.Println(hoy == Miercoles, hoy)
}
