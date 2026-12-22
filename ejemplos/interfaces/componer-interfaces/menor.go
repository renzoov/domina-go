package main

import "fmt"

type Lector interface{ Leer() string }
type Escritor interface{ Escribir(string) }
type Editor interface {
	Lector
	Escritor
}

type Nota struct{ t string }

func (n *Nota) Leer() string      { return n.t }
func (n *Nota) Escribir(s string) { n.t += s }

func main() {
	var e Editor = &Nota{"a"}
	e.Escribir("b")
	var l Lector = e
	fmt.Println(l.Leer())
}
