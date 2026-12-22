package main

import "fmt"

type Ficha struct {
	Nombre string
	Edad   *int // nil si no se sabe
}

func main() {
	ana := Ficha{Nombre: "Ana"}
	beto := Ficha{Nombre: "Beto", Edad: new(27)}

	fmt.Println(ana.Edad == nil, beto.Edad == nil)
}
