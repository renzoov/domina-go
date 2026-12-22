package main

import "fmt"

func main() {
	semana := [][]string{
		{"correr"},
		{},
		{"nadar", "leer", "cocinar"},
	}
	for dia, tareas := range semana {
		fmt.Println("día", dia, "tiene", len(tareas))
	}
}
