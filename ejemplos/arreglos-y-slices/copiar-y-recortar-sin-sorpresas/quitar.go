package main

import (
	"fmt"
	"slices"
)

func main() {
	cola := []string{"Ana", "Beto", "Caro", "Dani"}
	cola = slices.Delete(cola, 1, 2) // desde la 1, sin llegar a la 2
	fmt.Println(cola)

	cola = slices.Insert(cola, 1, "Eva")
	fmt.Println(cola)
}
