package main

import "fmt"

type Menu struct {
	Cursor   int
	Opciones []string
}

func actualizar(m Menu, tecla string) Menu {
	switch tecla {
	case "up":
	case "down":
	}
	return m
}

func main() {
	m := Menu{Opciones: []string{"pan", "té", "café"}}
	for _, t := range []string{"up", "down", "down", "down", "up"} {
		m = actualizar(m, t)
		fmt.Print(m.Opciones[m.Cursor], " ")
	}
}
