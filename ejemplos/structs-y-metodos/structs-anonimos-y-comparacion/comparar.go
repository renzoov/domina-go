package main

import "fmt"

type Persona struct {
	Nombre string
	Edad   int
}

func main() {
	a := Persona{"Ana", 31}
	b := Persona{"Ana", 31}
	fmt.Println(a == b)
	b.Edad++
	fmt.Println(a == b)
	fmt.Println(a == Persona{} || b == Persona{})
}
