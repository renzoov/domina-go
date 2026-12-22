package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
)

func Repetidos(archivos map[string]string) [][]string {
	grupos := map[[32]byte][]string{}
	for nombre, contenido := range archivos {
		h := sha256.Sum256([]byte(contenido))
		grupos[h] = append(grupos[h], nombre)
	}
	var r [][]string
	for _, g := range grupos {
		if len(g) > 1 {
			slices.Sort(g)
			r = append(r, g)
		}
	}
	slices.SortFunc(r, slices.Compare)
	return r
}

func main() {
	fmt.Println(Repetidos(map[string]string{
		"a.jpg": "gato", "copia.jpg": "gato", "b.jpg": "perro", "z/a.jpg": "gato",
	}))
}
