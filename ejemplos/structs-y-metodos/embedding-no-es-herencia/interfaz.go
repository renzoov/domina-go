package main

import "fmt"

type Sonoro interface{ Sonido() string }

type Perro struct{}
type Gato struct{}

func (Perro) Sonido() string { return "guau" }
func (Gato) Sonido() string  { return "miau" }

func main() {
	for _, s := range []Sonoro{Perro{}, Gato{}} {
		fmt.Println(s.Sonido())
	}
}
