package main

import "fmt"

func trabajar() {
	fmt.Println("abre la puerta")
	defer fmt.Println("cierra la puerta")
	fmt.Println("enciende la luz")
	defer fmt.Println("apaga la luz")
	fmt.Println("trabaja")
}

func main() {
	trabajar()
}
