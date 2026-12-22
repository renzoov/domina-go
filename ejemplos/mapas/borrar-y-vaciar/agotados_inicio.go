package main

import "fmt"

func main() {
	stock := map[string]int{"pan": 3, "café": 0, "jugo": 5, "té": 0}

	// Recorre el mapa y borra los agotados

	fmt.Println(stock)
}
