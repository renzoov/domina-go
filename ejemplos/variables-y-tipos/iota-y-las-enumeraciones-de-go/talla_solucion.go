package main

import "fmt"

type Talla int

const (
	Chica Talla = iota
	Mediana
	Grande
)

func main() {
	fmt.Println(Chica, Mediana, Grande)
}
