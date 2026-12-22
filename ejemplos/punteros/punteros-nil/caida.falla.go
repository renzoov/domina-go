package main

import "fmt"

type Usuario struct{ Nombre string }

func buscar(id int) *Usuario {
	if id == 1 {
		return &Usuario{"Ana"}
	}
	return nil
}

func main() {
	fmt.Println(buscar(1).Nombre)
	fmt.Println(buscar(2).Nombre)
}
