package main

import "fmt"

type Rectangulo struct{ Ancho, Alto int }

func (r Rectangulo) Area() int {
	return r.Ancho * r.Alto
}

func main() {
	mesa := Rectangulo{4, 3}
	fmt.Println(mesa.Area())
}
