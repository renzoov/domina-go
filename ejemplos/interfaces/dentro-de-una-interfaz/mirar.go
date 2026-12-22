package main

import "fmt"

type Animal interface{ Sonido() string }

type Perro struct{ Nombre string }

func (Perro) Sonido() string { return "guau" }

func main() {
	var a Animal
	fmt.Println(a == nil)

	a = Perro{"Rex"}
	fmt.Printf("%T %v\n", a, a)
	fmt.Println(a == nil, a.Sonido())
}
