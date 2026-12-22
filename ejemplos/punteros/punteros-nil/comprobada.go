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
	if u := buscar(2); u != nil {
		fmt.Println(u.Nombre)
	} else {
		fmt.Println("no existe")
	}
}
