package main

import (
	"fmt"
	"slices"
)

func main() {
	lunes := map[string]bool{"ana": true, "beto": true, "caro": true}
	martes := map[string]bool{"beto": true, "caro": true, "dani": true}

	var ambos []string
	for nombre := range lunes {
		if martes[nombre] {
			ambos = append(ambos, nombre)
		}
	}
	slices.Sort(ambos)
	fmt.Println("Los dos días:", ambos)
}
