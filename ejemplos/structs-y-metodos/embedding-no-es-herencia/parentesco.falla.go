package main

import "fmt"

type Animal struct{ Nombre string }

type Perro struct{ Animal }

func pesar(a Animal) { fmt.Println("pesando a", a.Nombre) }

func main() {
	p := Perro{Animal{"Rex"}}
	pesar(p.Animal)
	pesar(p)
}
