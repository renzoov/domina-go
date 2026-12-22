package main

import (
	"fmt"
	"iter"
	"slices"
)

func main() {
	nombres := slices.Values([]string{"Ana", "Beto", "Caro"})
	premios := slices.Values([]string{"oro", "plata"})

	sig, parar := iter.Pull(premios)
	defer parar()

	for n := range nombres {
		premio, ok := sig()
		if !ok {
			premio = "nada"
		}
		fmt.Println(n, premio)
	}
}
