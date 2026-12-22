package main

import "fmt"

type Libro struct {
	Autor  int
	Titulo string
}

func unir(autores []int, libros []Libro) map[int][]string {
	r := make(map[int][]string, len(autores))
	for _, a := range autores {
		r[a] = []string{}
	}
	for _, l := range libros {
		r[l.Autor] = append(r[l.Autor], l.Titulo)
	}
	return r
}

func main() {
	libros := []Libro{{1, "Rayuela"}, {2, "Ficciones"}, {1, "Bestiario"}}
	fmt.Println(unir([]int{1, 2, 3}, libros))
}
