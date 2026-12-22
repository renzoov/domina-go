package main

import "fmt"

type Campo struct {
	Limite int // 0: no es una lista
	Hijos  []Campo
}

func Coste(c Campo) int {
	return 1
}

func main() {
	nombre := Campo{}
	autor := Campo{Hijos: []Campo{nombre}}
	libros := Campo{Limite: 100, Hijos: []Campo{{}, autor}}
	fmt.Println(Coste(nombre), Coste(autor), Coste(libros))
}
