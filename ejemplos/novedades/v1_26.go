package main

import "fmt"

type Persona struct {
	Nombre string
	Edad   *int
}

func main() {
	//<
	p := Persona{Nombre: "Ana", Edad: new(30)}
	//>
	fmt.Println(p.Nombre, *p.Edad)
}
