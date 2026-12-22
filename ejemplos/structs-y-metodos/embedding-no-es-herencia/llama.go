package main

import "fmt"

type Base struct{}

func (Base) Nombre() string    { return "base" }
func (b Base) Mostrar() string { return "soy " + b.Nombre() }

type Hijo struct{ Base }

func (Hijo) Nombre() string { return "hijo" }

func main() {
	h := Hijo{}
	fmt.Println(h.Nombre())
	fmt.Println(h.Mostrar())
}
