package main

import (
	"fmt"
	"slices"
)

func atender(cola []string, n int) (atendidos, resto []string) {
	n = min(n, len(cola))
	return slices.Clone(cola[:n]), cola[n:]
}

func main() {
	cola := []string{"Ana", "Beto", "Caro", "Dani"}

	hoy, cola := atender(cola, 3)
	hoy[0] = "ANA"
	fmt.Println(hoy, cola)

	hoy, cola = atender(cola, 5)
	fmt.Println(hoy, len(cola))
}
