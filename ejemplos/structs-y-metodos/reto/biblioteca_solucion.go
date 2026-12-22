package main

import (
	"errors"
	"fmt"
)

type Libro struct {
	Titulo   string
	Prestado bool
}

type Biblioteca struct {
	libros map[string]*Libro
}

func NuevaBiblioteca(titulos ...string) *Biblioteca {
	b := &Biblioteca{libros: map[string]*Libro{}}
	for _, t := range titulos {
		b.libros[t] = &Libro{Titulo: t}
	}
	return b
}

func (b *Biblioteca) Prestar(titulo string) error {
	l, ok := b.libros[titulo]
	if !ok {
		return errors.New("no existe")
	}
	if l.Prestado {
		return errors.New("ya prestado")
	}
	l.Prestado = true
	return nil
}

func main() {
	b := NuevaBiblioteca("Go", "Redes")
	fmt.Println(b.Prestar("Go"))
	fmt.Println(b.Prestar("Go"))
	fmt.Println(b.Prestar("Cocina"))
	fmt.Println(b.libros["Go"].Prestado, b.libros["Redes"].Prestado)
}
