package main

import "fmt"

type Volador interface{ Volar() string }
type Nadador interface{ Nadar() string }

type AveAcuatica interface {
	Volador
	Nadador
}

type Pato struct{}

func (Pato) Volar() string { return "vuela" }
func (Pato) Nadar() string { return "nada" }

func aventura(a AveAcuatica) {
	fmt.Println(a.Volar(), "y", a.Nadar())
}

func main() {
	aventura(Pato{})
}
