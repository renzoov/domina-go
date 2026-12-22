package main

import (
	"fmt"
	"iter"
)

type Agenda struct {
	nombres   []string
	telefonos []string
}

func (a *Agenda) Anadir(n, t string) {
	a.nombres = append(a.nombres, n)
	a.telefonos = append(a.telefonos, t)
}

func (a *Agenda) All() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for i, n := range a.nombres {
			if !yield(n, a.telefonos[i]) {
				return
			}
		}
	}
}

func main() {
	var a Agenda
	a.Anadir("Ana", "555-1")
	a.Anadir("Beto", "555-2")
	for nombre, tel := range a.All() {
		fmt.Println(nombre, tel)
	}
}
