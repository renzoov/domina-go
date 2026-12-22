package main

import "fmt"

type Dia int

const (
	Lunes Dia = iota
	Martes
	Miercoles
)

func (d Dia) String() string {
	return [...]string{"Lunes", "Martes", "Miercoles"}[d]
}

func main() {
	fmt.Println(Martes, Miercoles)
}
