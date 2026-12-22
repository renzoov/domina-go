package main

import "fmt"

type Libro struct {
	Titulo  string
	Paginas int
	Leido   bool
}

func main() {
	l := Libro{Titulo: "Go"}
	fmt.Println(l.Paginas, l.Leido)
}
