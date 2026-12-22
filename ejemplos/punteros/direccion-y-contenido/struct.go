package main

import "fmt"

type Gato struct{ Nombre string }

func main() {
	g := &Gato{"Michi"}
	g.Nombre = "Tom"
	fmt.Println(g.Nombre, (*g).Nombre)
}
