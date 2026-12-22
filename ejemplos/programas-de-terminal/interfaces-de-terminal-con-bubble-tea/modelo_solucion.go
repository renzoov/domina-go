package main

import "fmt"

type Menu struct {
	Cursor   int
	Opciones []string
}

func actualizar(m Menu, tecla string) Menu {
	switch tecla {
	case "up":
		m.Cursor = max(m.Cursor-1, 0)
	case "down":
		m.Cursor = min(m.Cursor+1, len(m.Opciones)-1)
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
