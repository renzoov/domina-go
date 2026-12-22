package main

import (
	"context"
	"fmt"
)

type Libro struct {
	Titulo string
	Precio int
}

type consultas struct{ libros []Libro }

func (c consultas) Libros(_ context.Context, max *int) ([]Libro, error) {
	var r []Libro
	for _, l := range c.libros {
		if max == nil || l.Precio <= *max {
			r = append(r, l)
		}
	}
	return r, nil
}

func main() {
	c := consultas{[]Libro{{"Rayuela", 280}, {"Bestiario", 200}}}
	fmt.Println(c.Libros(context.Background(), nil))
	fmt.Println(c.Libros(context.Background(), new(250)))
}
