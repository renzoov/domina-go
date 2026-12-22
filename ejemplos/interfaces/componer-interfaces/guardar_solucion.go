package main

import "fmt"

type Lector interface{ Leer() string }
type Cerrable interface{ Cerrar() }

type Archivo interface {
	Lector
	Cerrable
}

type Memoria struct{ abierto bool }

func (m *Memoria) Leer() string { return "datos" }
func (m *Memoria) Cerrar()      { m.abierto = false }

func usar(a Archivo) {
	defer a.Cerrar()
	fmt.Println(a.Leer())
}

func main() {
	m := &Memoria{abierto: true}
	usar(m)
	fmt.Println(m.abierto)
}
