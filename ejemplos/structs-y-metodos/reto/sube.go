package main

import "fmt"

type Motor struct{ Potencia int }
type Auto struct {
	Motor
	Marca string
}

func main() {
	a := Auto{Marca: "Rayo"}
	a.Potencia = 90
	fmt.Println(a)
}
