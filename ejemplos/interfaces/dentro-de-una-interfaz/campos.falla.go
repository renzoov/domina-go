package main

import "fmt"

type Animal interface{ Sonido() string }

type Perro struct{ Nombre string }

func (Perro) Sonido() string { return "guau" }

func main() {
	var a Animal = Perro{"Rex"}
	fmt.Println(a.Nombre)
}
