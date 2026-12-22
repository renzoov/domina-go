package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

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
	var nombres map[int]string
	if slices.Contains(campos, "autor") {
		var ids []int
		for _, l := range libros {
			ids = append(ids, l.Autor)
		}
		slices.Sort(ids)
		nombres = autores(slices.Compact(ids))
	}
	var r []string
	for _, l := range libros {
		var partes []string
		for _, c := range campos {
			switch c {
			case "titulo":
				partes = append(partes, l.Titulo)
			case "precio":
				partes = append(partes, strconv.Itoa(l.Precio))
			case "autor":
				partes = append(partes, nombres[l.Autor])
			default:
				return nil, fmt.Errorf("no existe el campo %q", c)
			}
		}
		r = append(r, strings.Join(partes, " de "))
	}
	return r, nil
}

func main() {
	libros := []Libro{{"Rayuela", 280, 7}, {"Ficciones", 220, 3}, {"Bestiario", 200, 7}}
	fmt.Println(resolver(libros, []string{"titulo"}))
	fmt.Println(resolver(libros, []string{"titulo", "autor"}))
	fmt.Println(resolver(libros, []string{"color"}))
}
