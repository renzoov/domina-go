package main

import "fmt"

func main() {
	mesas := [][]string{
		{"Ana", "Beto"},
		{"Caro", "Dani"},
		{"Eva", "Fede"},
	}

buscar:
	for m, mesa := range mesas {
		for _, nombre := range mesa {
			if nombre == "Dani" {
				fmt.Println("Dani está en la mesa", m)
				break buscar
			}
		}
		fmt.Println("En la mesa", m, "no está")
	}
}
