package main

import "fmt"

type Animal interface {
	Sonido() string
}

type Perro struct{}
type Gato struct{}

func (Perro) Sonido() string { return "guau" }
func (Gato) Sonido() string  { return "miau" }

func presentar(a Animal) {
	fmt.Println("Hace", a.Sonido())
}

func main() {
	presentar(Perro{})
	presentar(Gato{})
}
