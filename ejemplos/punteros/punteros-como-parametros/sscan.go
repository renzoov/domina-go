package main

import "fmt"

func main() {
	var nombre string
	var edad int
	n, err := fmt.Sscan("Ana 31", &nombre, &edad)
	fmt.Println(nombre, edad, n, err)
}
