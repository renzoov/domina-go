package main

import "fmt"

type Libro struct {
	Autor  int
	Titulo string
}

func unir(autores []int, libros []Libro) map[int][]string {
	r := map[int][]string{}
	return r
}

func main() {
	libros := []Libro{{1, "Rayuela"}, {2, "Ficciones"}, {1, "Bestiario"}}
	fmt.Println(unir([]int{1, 2, 3}, libros))
}
