package main

import "fmt"

func abrir()  { fmt.Println("abierto") }
func cerrar() { fmt.Println("cerrado") }

func main() {
	abrir()
	defer cerrar()
	fmt.Println("trabajando")
}
