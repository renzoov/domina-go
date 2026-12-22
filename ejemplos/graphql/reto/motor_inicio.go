package main

import "fmt"

type Libro struct {
	Titulo string
	Precio int
	Autor  int
}

func autores(ids []int) map[int]string {
	fmt.Println("leo autores", ids)
	todos := map[int]string{3: "Jorge", 7: "Julio"}
	r := map[int]string{}
	for _, id := range ids {
		r[id] = todos[id]
	}
	return r
}

func resolver(libros []Libro, campos []string) ([]string, error) {
	return nil, nil
}

func main() {
	libros := []Libro{{"Rayuela", 280, 7}, {"Ficciones", 220, 3}, {"Bestiario", 200, 7}}
	fmt.Println(resolver(libros, []string{"titulo"}))
	fmt.Println(resolver(libros, []string{"titulo", "autor"}))
	fmt.Println(resolver(libros, []string{"color"}))
}
