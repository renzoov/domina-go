package main

import "fmt"

func subir(nivel int) int {
	return nivel + 1
}

func main() {
	nivel := 3
	nivel = subir(nivel)
	fmt.Println("Nivel", nivel)
}
