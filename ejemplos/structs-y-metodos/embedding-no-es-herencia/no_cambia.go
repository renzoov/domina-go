package main

import "fmt"

type Animal struct{}

func (Animal) Sonido() string { return "..." }
func (a Animal) Hablar()      { fmt.Println("dice", a.Sonido()) }

type Perro struct{ Animal }

func (Perro) Sonido() string { return "guau" }

func main() {
	p := Perro{}
	fmt.Println(p.Sonido())
	p.Hablar()
}
