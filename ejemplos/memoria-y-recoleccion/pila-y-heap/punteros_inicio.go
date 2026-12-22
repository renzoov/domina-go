package main

import "fmt"

type Libro struct {
	Titulo  string
	Paginas int
}

func Mayor(ls []Libro) *Libro {
	return nil
}

func main() {
	fmt.Println(Mayor([]Libro{{"Go", 300}, {"C", 270}}))
	fmt.Println(Mayor(nil))
}
