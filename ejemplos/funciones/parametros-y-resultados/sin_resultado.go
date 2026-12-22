package main

import "fmt"

func saludar(nombre string) {
	fmt.Println("Hola,", nombre)
}

func iniciales(nombre, apellido string) string {
	return nombre[:1] + apellido[:1]
}

func main() {
	saludar("Ana")
	fmt.Println(iniciales("Ana", "Torres"))
}
