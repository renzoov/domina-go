package main

import "fmt"

func main() {
	var saludos []func()
	for _, nombre := range []string{"Ana", "Beto", "Caro"} {
		saludos = append(saludos, func() {
			fmt.Println("Hola,", nombre)
		})
	}
	for _, saludar := range saludos {
		saludar()
	}
}
