package main

import "fmt"

type Persona struct {
	Nombre string
	Edad   int
	Ciudad string
}

func main() {
	ana := Persona{Nombre: "Ana", Edad: 31, Ciudad: "Lima"}
	ana.Edad++

	fmt.Println(ana.Nombre, ana.Edad)
	fmt.Printf("%+v\n", ana)
}
