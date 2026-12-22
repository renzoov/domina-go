package main

import "fmt"

func subir(nivel int) {
	nivel++
}

func main() {
	nivel := 3
	subir(nivel)
	fmt.Println("Nivel", nivel)
}
