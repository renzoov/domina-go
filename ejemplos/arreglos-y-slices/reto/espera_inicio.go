package main

import "fmt"

func atender(cola []string, n int) (atendidos, resto []string) {
	return nil, cola
}

func main() {
	cola := []string{"Ana", "Beto", "Caro", "Dani"}

	hoy, cola := atender(cola, 3)
	hoy[0] = "ANA"
	fmt.Println(hoy, cola)

	hoy, cola = atender(cola, 5)
	fmt.Println(hoy, len(cola))
}
